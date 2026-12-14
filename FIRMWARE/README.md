# SmartLibrary ESP32 — Masa A-1

Bu klasörde **kullanıcının test ettiği pinlerle aynı** bağlantıları kullanan
birleştirilmiş firmware bulunur. Sensörler LED'i yerel olarak yönetir;
Wi-Fi bağlıyken **her 5 saniyede** Go API'ye JSON telemetri gönderilir.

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

**LED:** Kırmızı = radar insan görüyor; yeşil = radar boş görüyor.
Backend 30 saniye varlık doğrulaması yaptığından LED ile API'nin
`occupied` durumuna geçmesi arasında kısa gecikme normaldir.
Sarı `grace` LED'i henüz yazılmadı; bunun için backend durumunu ESP32'ye
geri döndüren ayrı bir özellik gerekir.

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
