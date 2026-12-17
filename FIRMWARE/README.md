# SmartLibrary ESP32 — Masa A-1

Bu klasörde gerçek masa A-1 için test edilen bağlantıları kullanan
birleştirilmiş firmware bulunur. ESP32, Wi-Fi üzerinden **her 5 saniyede**
Go API'ye JSON telemetri gönderir (HTTP 204) ve ardından
`GET /api/desks/1` isteği ile backend'in güncel masa durumunu okuyarak
RGB LED'i senkronize eder. Yeni kütüphane veya `secrets.h` ayarı gerektirmez.

## Pin bağlantıları

| Donanım | ESP32 |
|---|---|
| LD2410C OUT | P33 / GPIO33 |
| LD2410C VCC / GND | 5V / ortak GND |
| DHT22 DATA | P4 / GPIO4 |
| DHT22 VCC / GND | 3V3 / ortak GND |
| LDR + 10kΩ birleşim noktası | P34 / GPIO34 |
| LDR diğer ucu | 3V3 |
| 10kΩ diğer ucu | GND |
| RGB ortak anot (+) | 3V3 |
| RGB kırmızı / yeşil / mavi | GPIO25 / GPIO26 / GPIO27 (her renk için 220Ω seri direnç) |

## LED mantığı (backend ile senkron)

| Radar (2 sn debounce) | Backend durumu | LED | Anlamı |
| --- | --- | --- | --- |
| İnsan algılamıyor | `empty` | 🟢 Yeşil | Masa boş ve kullanıma açık |
| İnsan algılıyor | `display_status=pending` | 🟡 Sarı | Sensör veya kullanıcı check-in onayı bekleniyor |
| İnsan algılıyor | `display_status=occupied` | 🔴 Kırmızı | Sensör ve kimlikli kullanıcı check-in'i doğrulandı |
| İnsan algılamıyor | `display_status=grace` veya `pending` | 🟡 Sarı | Masa hâlen kullanımda / geçici ayrılma |
| Herhangi biri | `display_status=offline` veya 30 sn'den uzun senkronize olmadı | 🟡 Sarı | Bağlantı belirsiz; yanlış boş veya onaylanmış dolu göstermeyi önler |

- ESP32 radarı yaklaşık 2 saniyede doğrular ve yeni kişiyi ilk etapta
  **sarı** gösterir. Backend'de `OCCUPY_CONFIRM=30s` dolunca `occupied`
  olur ve bir sonraki durum okumasında LED **kırmızıya** geçer.
- Kişi ayrılınca `GRACE_PERIOD=10m` boyunca masa **sarı** kalır;
  check-in sürüyorsa geri gelince LED **kırmızı** olur. Sensörün 10 dakika
  sonunda boşalması kullanıcı check-in'ini otomatik kapatmaz; ancak
  checkout yapıldıktan sonra masa boşsa **yeşil** olur.
- Sarı renk iki tür beklemeyi gösterir: **30 sn sensör onayı** veya
  **QR üzerinden kullanıcı check-in onayı**. Kimlikli check-in ayrı API ile
  yapılır, QR URL'si tek başına kimlik/fiziksel konum kanıtı değildir.
- ESP32, başarılı her telemetri POST'undan sonra `GET /api/desks/1` yapar.
  Backend yanıtı geçersizse veya ulaşılamazsa son durum kısa süre korunur;
  30 saniye boyunca yeni durum alınamazsa radar boşken **sarı** gösterilir.
- Sarı LED yalnızca `grace` demek değildir: API bağlantısı bilinmiyorken de
  yanlışlıkla yeşil göstermek yerine sarı güvenli renk kullanılır.
- Common-anode LED'de sarı için kırmızı ve yeşil bacaklar birlikte LOW yapılır;
  mavi bacak kapalıdır.

## Kurulum (Arduino IDE)

1. ESP32 Dev Module kartını ve CP210x sürücüsünü kurun.
2. Adafruit **DHT sensor library** ve **Adafruit Unified Sensor** kütüphanelerini kurun.
3. `smartlibrary_desk_01/smartlibrary_desk_01.ino` dosyasını açın.
4. `secrets.example.h` dosyasını **aynı klasörde** `secrets.h`
   olarak kopyalayın; gerçek Wi-Fi bilgilerini sadece bu dosyaya yazın.
5. `WIFI_SSID` / `WIFI_PASSWORD` 2,4 GHz ağınızı göstermeli.
6. Windows bilgisayarınızda `ipconfig` ile **Wi-Fi/Ethernet IPv4 adresinizi**
   bulun. `TELEMETRY_URL` içine **bilgisayarın IP adresini** koyun,
   ESP32'nin `192.168.1.140` adresini değil.
7. Önce [BACKEND/README.md](../BACKEND/README.md) yönergeleriyle
   Go API ve PostgreSQL'i çalıştırın. Aynı ağdaki bilgisayardan
   `http://localhost:8080/healthz` ile kontrol edin.
8. ESP32'yi USB'den bağlayın, kodu yükleyin; Serial Monitor: **115200**.

Backend varsayılan olarak `:8080` üzerinden bütün arayüzlerde
dinler. Windows Güvenlik Duvarı engelliyorsa yalnızca **özel ağda**
ESP32'den gelen TCP 8080 erişimine izin verin. ESP32 ve bilgisayar
aynı erişilebilir yerel ağda olmalı; misafir Wi-Fi ağları cihazların
birbirini görmesini engelleyebilir.

## Beklenen telemetri

```json
{
  "desk_id": 1,
  "presence": true,
  "temperature": 24.2,
  "humidity": 54.7,
  "light_raw": 2373
}
```

Başarılı HTTP cevabı: **204**. `GET http://localhost:8080/api/desks/1`
ile `last_seen` ve sensör değerlerini kontrol edin. DHT22 okumaları
geçersizse sıcaklık/nem alanları atlanır, backend eski ölçümlerini korur.

## Gerçek LED testi

1. Backend, PostgreSQL ve ESP32'yi çalıştırın; Serial Monitor'de
   `POST /api/desks/telemetry -> HTTP 204` satırlarını görün.
2. Radar boşken API'de `status: empty` olduğunu doğrulayın: LED **yeşil**.
3. Radar önüne geçin; yaklaşık 2 saniye sonra LED **sarı** olur.
   API hâlâ `empty` olabilir: bu beklenen geçiş durumudur.
4. Yaklaşık 30 saniye kesintisiz algılamadan sonra API `status=occupied`
   olur, ancak `display_status=pending` ve LED **sarı** kalır.
   QR sayfasında giriş yapıp `Masayı kullanmaya başla` seçin.
   `display_status=occupied` sonrası LED **kırmızı** olmalıdır.
5. Radardan uzaklaşın: LED **sarı**; API'de `grace` görmelisiniz.
6. 10 dakika dolmadan geri dönün: LED **kırmızı**, API'de `occupied`.
   Aynı çalışma oturumu sürer.
7. Yeniden ayrılıp 10 dakika boyunca geri gelmeyin: API `empty`;
   LED **yeşil** olmalıdır.
8. API erişimini test amacıyla keserseniz: son başarılı okuma üzerinden
   30 saniye geçince radar boşken LED **sarı** kalmalıdır.

Serial Monitor durum değişikliğinde `Backend masa durumu: grace` gibi
satırlar gösterir. Firmware'in güncel kodunu test etmek için, PR merge
edildikten sonra son sürümü ESP32'ye **yeniden yüklemek gerekir**.
Çalışan backend API'sinde değişiklik yoktur.

**Önemli:** QR ile kullanıcı check-in işlevi ayrı Go/React modülündedir.
Bu LED testinin kabulü için QR girişinin de başarıyla tamamlanması gerekir.
PWA kurulumu, LED testinden ayrı değerlendirilir.

**HTTP güvenliği:** Bu örnek yalnızca güvenilir yerel ağda kullanılmalıdır.
İnternet erişimi açmadan önce HTTPS/TLS veya güvenli bir ağ geçidi
ve cihaz anahtarı yapılandırılmalıdır. `secrets.h` repoya eklenmez.

## Sorun giderme

- **HTTP -1:** Genellikle bilgisayar IP'si yanlış, ağlar ayrı ya da Windows
  Güvenlik Duvarı 8080 portunu kapatıyor.
- **HTTP 401:** `DEVICE_API_KEY` backend ile aynı değil.
- **HTTP 404:** `TELEMETRY_URL` yanlış veya masa kimliği bulunamadı.
- **HTTP 409:** Sanal masa ID'sine gönderim yapılıyor. Gerçek masa `desk_id=1`.
- **HTTP 400:** Backend sensör değerini/aralığını reddetti.
- **Wi-Fi bağlanmıyor:** ESP32 sadece 2,4 GHz destekler.
