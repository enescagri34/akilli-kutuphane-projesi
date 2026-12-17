# SmartLibrary Backend

Go + Gin + PostgreSQL. Uç noktalar kök dizindeki [API_SOZLESMESI.md](../API_SOZLESMESI.md) ile birebir uyumludur.

## Hızlı başlangıç

Gerekenler: Go 1.25.6+, Docker Desktop. PostgreSQL Docker içinde **5432**,
bilgisayarda ise varsayılan olarak **5433** portuna bağlanır. Bu, Windows'ta daha
önceden kurulu PostgreSQL'in 5432 portuyla çakışmayı önler.

**Windows / PowerShell:**

```powershell
cd BACKEND
docker compose up -d db
docker compose ps
go run ./cmd/server
```

**Linux/macOS veya make kurulu ortamlar:**

```bash
cd BACKEND
make db
make run
```

Sunucu açılınca http://localhost:8080/healthz adresi
`{"status":"ok"}` döndürür. İlk açılışta tablolar ve 30 masa
(A-1…C-10) oluşturulur.

> `.env.example` örnektir. `go run` komutu `.env` dosyasını **kendiliğinden
> okumaz**; ortam değişkenlerini PowerShell'de `$env:DEGISKEN="deger"`
> şeklinde tanımlayabilirsiniz. `make run` ise Makefile aracılığıyla `.env`
> değişkenlerini yükler.
>
> `FATAL: role "smartlibrary" does not exist` hatası alırsanız, büyük
> olasılıkla 5432'de çalışan başka bir PostgreSQL'e bağlanıyorsunuz.
> `docker compose ps` ile yeni veritabanını kontrol edin; `DATABASE_URL`
> içinde `localhost:5433` kullandığınızdan emin olun.
> **Mevcut veritabanlarınızı silmek için `docker compose down -v` kullanmayın.**

İlk açılışta tablolar ve 30 masa (A-1…C-10) otomatik oluşturulur. Frontend varsayılan olarak canlı API kullanır;
Vite `/api` isteklerini 8080'e yönlendirir.

## Uç noktalar

| Yöntem | Yol | Açıklama |
|---|---|---|
| POST | `/api/desks/telemetry` | ESP32 sensör verisi. Başarılıysa `204`. |
| GET | `/api/desks` | 30 masanın durumu |
| GET | `/api/desks/:id` | Tek masa, yoksa `404` |
| GET | `/api/desks/:id/sessions` | Masanın bugünkü oturumları, en yenisi önce |
| GET | `/api/analytics/usage` | Yönetici paneli istatistikleri |
| GET | `/healthz` | Sağlık kontrolü |

Hatalar `{"error": "..."}` biçimindedir.

## Masa durumu nasıl belirlenir

**Sensör oturumları**, kullanıcı check-in'inden farklıdır; sensörden otomatik çıkarılır:

```
empty ──(varlık 30 sn kesintisiz)──▶ occupied ──(varlık yok)──▶ grace
  ▲                                     ▲                         │
  │                                     └──(geri döndü)───────────┤
  └───────────────(10 dk doldu: oturum ayrılma anında biter)──────┘
```

- Oturumun başlangıcı, varlığın **ilk algılandığı** andır (30 sn sonrası değil).
- Bekleme süresi dolarsa oturum, kişinin **ayrıldığı** anda bitmiş sayılır.
- Masadan 2 dk veri gelmezse varlık "yok" kabul edilir; masa güvenli biçimde grace → empty olur.
- Veri gelmese de zaman aşımlarını her 5 sn'de bir arka plan döngüsü kontrol eder.

## ESP32 için

```bash
curl -X POST http://<bilgisayar-ip>:8080/api/desks/telemetry \
  -H 'Content-Type: application/json' \
  -d '{"desk_id":1,"presence":true,"temperature":23.8,"humidity":47,"light_raw":1680}'
```

- `desk_id` ve `presence` zorunlu. `temperature`, `humidity`, `light_raw` okunamadıysa gönderilmeyebilir
  (ör. DHT22 hatası); masanın son bilinen değeri korunur.
- Aralıklar: sıcaklık −40…80, nem 0…100, `light_raw` 0…4095. Aralık dışı değer `400` döner.
- Yalnızca gerçek masa (masa 1) HTTP ile veri alır; sanal masalara gönderim `409` döner.
- `.env` içinde `DEVICE_API_KEY` ayarlanırsa her istekte `X-Device-Key: <anahtar>` başlığı gerekir.
- Önerilen gönderim aralığı 2–10 sn (2 dk'dan seyrek olmamalı).
- ESP32'deki tam örnek: `../FIRMWARE/smartlibrary_desk_01/`. Cihazın
  Wi-Fi şifresini ve bilgisayar IP adresini `secrets.h` dosyasında saklayın.
- HTTP yalnızca güvenilir yerel ağ içindir. Başka ağlara açmadan önce TLS ve
  cihaz anahtarını etkinleştirin.

## Sanal masalar (simülatör)

Masa 2–30 sanal masadır. `SIMULATOR_ENABLED=true` iken backend bu masalar için öğleden sonra yoğunlaşan,
kısa molalar içeren gerçekçi veri üretir. `SIMULATOR_BACKFILL=true` ise ilk açılışta bu haftanın geçmiş
oturumları da üretilir; yönetici grafikleri ilk andan doludur.

Gerçek ve sanal veri karışmaz: `telemetry` ve `sessions` tablolarında `is_simulated` sütunu tutulur.

## Ayarlar

`.env.example` dosyasına bakın. Test ederken 30 sn / 10 dk beklememek için süreler kısaltılabilir:

```bash
OCCUPY_CONFIRM=5s GRACE_PERIOD=20s TICK_INTERVAL=1s make run
```

## Testler

```bash
make test      # birim testleri (veritabanı gerekmez)
make test-db   # + PostgreSQL üzerinde analitik testleri (önce `make db`)
```

## Klasör yapısı

```
cmd/server/              giriş noktası
internal/config/         ortam değişkenleri
internal/database/       bağlantı + gömülü SQL migration'lar (migrations/)
internal/desk/           durum makinesi (state.go) ve veritabanı servisi
internal/analytics/      /api/analytics/usage hesapları
internal/simulator/      sanal masa verisi
internal/api/            HTTP handler'ları
```

## Kullanıcı girişi ve QR ile check-in

Yeni migration `002_user_checkins.sql` kullanıcıları ve
sensör oturumlarından **ayrı** kullanıcı girişlerini kaydeder.
Kullanıcı şifreleri bcrypt ile hash'lenir; rastgele 12 saatlik oturum
token'larının veritabanına yalnızca SHA-256 özeti yazılır.

| Yöntem | Uç nokta | Kimlik |
|---|---|---|
| POST | `/api/auth/register` | `{"username":"...","password":"..."}`; ilk token |
| POST | `/api/auth/login` | Token döndürür |
| POST | `/api/auth/logout` | Bearer |
| GET | `/api/me/checkin` | Bearer; aktif kişisel oturum veya `null` |
| POST | `/api/desks/:id/checkin` | Bearer; gerçek masada 30 sn sensör onayı gerekir |
| POST | `/api/desks/:id/checkout` | Bearer; yalnızca kendi oturumu kapanır |

Bearer token başlığı: `Authorization: Bearer <token>`.
Aynı kullanıcı ya da aynı masa için iki aktif check-in'e veritabanı izin vermez.
Kullanıcı yokken `absent_since` tutulur ve `WARNING_AFTER=30m`
geçilince `/api/me/checkin` yanıtındaki `absence_warning=true` olur.
Bu **panel içi uyarıdır**; push/SMS yoktur. 10 dk sensör `grace`
süresi ayrı bir veri akışıdır; kullanıcı check-in'i otomatik kapatılmaz.

`CHECKIN_REQUIRED=true` varsayılandır: gerçek masada sensör 30 sn onaylansa
dahi kullanıcı check-in olmadan `display_status=pending` (sarı) kalır.
Sadece aktif check-in + sensör onaylandığında kırmızı olur.
Acil yerel demo için `CHECKIN_REQUIRED=false` eski yalnızca sensör
davranışını sağlar. `status` alanı değişmez; `display_status` boş,
bekleyen, dolu, grace ve çevrimdışı durumlarını döndürür.

**Güvenlik:** Bu özellik güvenilir LAN prototipidir. QR URL'si
kopyalanabilir; parola/giriş HTTP üzerinden internette kullanılmamalıdır.
Gerçek dağıtımda TLS, rate limiting, hesap doğrulama, role-based admin
yetkileri ve fiziksel QR kanıtı gereklidir. Admin analitiğinde şu an
yetki kontrolü bulunmuyor.

## Henüz tamamlanmayan ürünleştirme

Mobil push/SMS, ödeme, kampüs SSO, çoklu cihaz kimlik altyapısı,
TLS üzerinden dağıtım ve oturum kurtarma/paketleme sürüm sonrası işlerdir.
