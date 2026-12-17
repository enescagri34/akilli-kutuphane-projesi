# SmartLibrary — Devre pin/bağlantı envanteri

> Bu belge **Fritzing'e aktarılacak doğrulanmış netlist** niteliğindedir.
> Doğrudan Fritzing `.fzz` proje dosyası değildir. `.fzz` için fiziksel
> prototiple birebir eşleştirilmiş breadboard görünümü çizilip kaydedilmelidir.

## Güç / ortak toprak

- ESP32 5V/VIN → LD2410C VCC (**modülün gerçek 5V gereksinimini doğrulayın**)
- ESP32 3V3 → DHT22 modül VCC, LDR, RGB LED ortak anot (+).
- Tüm GND noktaları ortak: ESP32 GND, LD2410C GND, DHT22 GND,
  LDR bölücü alt direnci GND.
- 5V ve 3V3 hatları birleştirilmez.

## Veri pinleri ve dirençler

| Elektronik parça | ESP32 pin | Devre |
|---|---|---|
| LD2410C OUT | GPIO33 | Radar OUT dijital varlık |
| DHT22 DATA | GPIO4 | DHT22 üç pin modül DATA |
| LDR ölçüm noktası | GPIO34 (ADC1) | 3V3 → LDR → **ölçüm düğümü** → 10 kΩ → GND |
| RGB kırmızı katot | GPIO25 | GPIO25 → 220 Ω → LED R (ortak anot 3V3) |
| RGB yeşil katot | GPIO26 | GPIO26 → 220 Ω → LED G |
| RGB mavi katot | GPIO27 | GPIO27 → 220 Ω → LED B |

**LED uyarısı:** Ortak anot modelinde GPIO LOW kanalı yakar.
ESP32 çıkışı üzerine **her renk için ayrı 220 Ω seri direnç** yerleştirin.
Mavi kanal normal kullanımda kapalı; sarı = R ve G aynı anda açık.

## Elektronik kontrol listesi

1. LD2410C OUT lojik seviyesini kullanılan kart modelinin veri sayfasından
   kontrol et; ESP32 GPIO'suna 5V uygulanmamalıdır.
2. DHT22 3-pin modülde pull-up direnci olup olmadığını fiziksel kart üzerinden
   doğrula; çıplak 4-pin DHT22 için DATA pull-up gerekir.
3. LDR bölücüyü breadboard üzerinde **ortak düğümden** GPIO34'e bağla.
4. Tüm GND'leri ortakla ve sensörleri birlikte yük altında test et.
5. LED pinlerinde üç ayrı 220 Ω olduğunu kontrol et.
6. `FIRMWARE/smartlibrary_desk_01/smartlibrary_desk_01.ino` içindeki
   sabit pin değerleriyle breadboard çizimini karşılaştır.
7. Fiziksel devre fotoğrafını, Fritzing .fzz dosyasını ve dışa aktarılan
   bağlantı PNG'sini teslim klasörüne ekle.

## Fritzing'e uygun parça isimleri

- ESP32 DevKit V1 (38-pin) — doğru pinout parçası seçilmeli.
- Generic 3-pin DHT22 breakout; 24 GHz LD2410C OUT modülü (gerekirse
  kullanıcı tanımlı parça/generic pin header).
- LDR photoresistor, 10 kΩ resistor, common-anode RGB LED, 220 Ω ×3,
  breadboard, jumper wires.

**Önemli:** Bu belge pinlerin mantıksal eşlemesini tanımlar;
kabloların breadboard üzerindeki gerçek fiziksel yerleşimini veya
Fritzing yazılımında açılan native `.fzz` dosyasını henüz temsil etmez.
