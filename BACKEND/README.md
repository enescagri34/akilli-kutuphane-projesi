# SmartLibrary Backend

Go + Gin + PostgreSQL. Uç noktalar kök dizindeki [API_SOZLESMESI.md](../API_SOZLESMESI.md) ile birebir uyumludur.

## Hızlı başlangıç

Gerekenler: Go 1.25+, Docker.

```bash
cd BACKEND
cp .env.example .env   # isteğe bağlı, varsayılanlar zaten çalışır
make db                # PostgreSQL'i Docker'da başlatır
make run               # http://localhost:8080
```

İlk açılışta tablolar ve 30 masa (A-1…C-10) otomatik oluşturulur. Frontend'i gerçek veriye geçirmek için
`FRONTEND/src/api/desks.ts` ve `FRONTEND/src/api/analytics.ts` içindeki `USE_MOCK` değeri `false` yapılır;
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

Oturumlar giriş/NFC ile değil, sensörden otomatik çıkarılır:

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

## Sonraki aşama

NFC check-in/check-out, öğrenci hesabı, 30 dk ayrılma uyarıları frontend'de ilgili ekranlar
hazır olunca eklenecek.
