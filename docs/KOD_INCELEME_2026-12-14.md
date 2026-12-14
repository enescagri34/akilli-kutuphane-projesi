# Kod incelemesi — 14 Aralık 2026

İncelenen kaynak: GitHub `main` dalında Go/Gin backend, PostgreSQL,
simülatör, React/TypeScript frontend, API sözleşmesi ve proje README'si.

Bu not, incelenen **kaynak koda** göre hazırlanmıştır; gerçek cihaz ve
tarayıcı uçtan uca testi yapılmadan "tamamlandı" denmemelidir.

## Bu düzeltme dalında ele alınanlar

| Alan | İnceleme bulgusu | Düzenleme |
|---|---|---|
| PostgreSQL | Windows'taki mevcut 5432 PostgreSQL servisiyle çakışma | Docker host portu 5433; varsayılan bağlantı adresleri güncellendi. |
| Sensör zaman aşımı | 2 dk veri gelmeyince `presence=true` API'de kalabilir | Stale varlık temizlenir; ilgili birim testleri eklendi. |
| Uzun ağ kesintisi | Yeni `presence=true` gelmesi eski sensör oturumunu sonsuza dek sürdürüyordu | Eski zaman aşımı önce kapatılıp yeni varlık için ayrı 30 saniyelik onay başlatılır. |
| React API | İki uçta `USE_MOCK=true` | Varsayılan canlı API; `VITE_USE_MOCK=true` ile ayrı demo modu. |
| İlk açılış | `null` sensörler ve `last_seen` UI'da bozuk gösterim ve puanlama doğurabilir | Nullable tipler, `—` görünümü ve ölçümsüz masaların önerilmemesi. |
| ESP32 | Repo içinde birleşik canlı veri gönderen firmware yoktu | Test edilmiş pin düzenini temel alan Wi-Fi + HTTP telemetri örneği. |
| Dokümanlar | Kök README eski API yolunu gösteriyordu | Gerçek `POST /api/desks/telemetry` ve diğer aktif yollar düzeltildi. |
| Regresyon | Tekrarlanabilir otomatik bütünleştirme kontrolü yoktu | GitHub Actions Go+PostgreSQL ve frontend build/lint iş akışı. |

## Açık kalan önemli özellikler

1. **NFC + kimlik doğrulamalı check-in/check-out:** Henüz backend endpointleri
   ve kullanıcı hesap mekanizması yok. Şu anki otomatik `sessions` kayıtları
   kişinin kimliğini değil, sadece radar tabanlı fiziksel kullanımı temsil eder.
2. **30 dakika ayrılma uyarısı:** Ayrılmış kullanıcıya bildirim akışı yok.
   Backend'in mevcut `GRACE_PERIOD=10m` sensör kaynaklı oturum
   sonlandırma süresidir; bu uyarıyla aynı şey değildir.
3. **Cihaz güvenliği:** `DEVICE_API_KEY` varsayılan olarak boş.
   Demo LAN'ında işe yarar; internet veya kampüs ağına açılmadan önce
   zorunlu cihaz doğrulama, TLS ve erişim sınırlaması gerekir.
4. **Offline/güvenilirlik:** ESP32 bağlantı kopunca telemetriyi yerelde
   kuyruklamıyor. Gerekirse sonraki sürümde yeniden deneme/kuyruk ekleyin.
5. **Gerçek cihaz kabul testi:** HTTP 204, `GET /api/desks/1` değerleri,
   frontend canlı harita değişimi ve 30 saniyelik backend doğrulaması
   gerçek ağ üzerinde teyit edilmeli.
6. **NFC bağlantısının kopyalanması:** Düz NDEF URL fiziksel konum kanıtı
   değildir; README'de belirtilen kısıt geçerlidir.
7. **Masa `grace` LED'i:** RGB LED'in sarı `grace` göstermesi,
   ESP32'nin backend durumunu okuması olmadan mümkün değil. Şu an kırmızı
   / yeşil radar durumudur.
8. **Rapor kapsamı:** UML, Fritzing, Business Model Canvas, Big Data ölçekleme
   ve test kanıtları kaynak kod dışında ayrıca tamamlanmalı.

## Test planı

- `BACKEND` içinde `docker compose up -d db`, `go run ./cmd/server`.
- `http://localhost:8080/healthz` → 200, `{"status":"ok"}`.
- `http://localhost:8080/api/desks` → 30 masa.
- ESP32'nin bilgisayar IPv4 adresindeki `:8080/api/desks/telemetry`
  uç noktasına 5 sn aralıkla HTTP 204 alması.
- Masaya 30 sn oturunca `occupied`, kalkınca `grace`, 10 dk sonra
  `empty` (testte süreleri kısaltabilirsiniz).
- `FRONTEND` içinde `npm ci`, `npm run dev`; mock kapalıyken
  gerçek A-1 ölçümlerinin görünmesi.
- Boş veritabanında ölçümsüz masa detayında `—` görünmesi.
- GitHub Actions'ta Go+DB testleri, frontend build/lint.

## Bilinen bilinçli farklılıklar

Backend sensör okumasını 30 sn onaylar, ESP32 LED ise kendi 2 sn
debounce sonrasında radar durumunu gösterir. Bu iki süre farklı amaçlar
için kullanılır. Bu PR, oturum algoritmasını kullanıcı hesaplarına
bağlayacak büyük bir yeniden tasarım **yapmaz**.
