# SmartLibrary — BSM313 Proje Teslim Raporu
**IoT Tabanlı Akıllı Kütüphane Masa Doluluk ve Kullanım Yönetimi**

**Ders:** BSM313 Nesnelerin İnterneti ve Uygulamaları  
**Üniversite:** Sakarya Üniversitesi — Bilgisayar Mühendisliği  
**Proje ekibi:** 3 öğrenci (isimler SABİS tesliminde doldurulacak)  
**Tarih:** 18 Aralık 2026  
**Revizyon:** Teslime hazırlık; son gerçek cihaz kabul testleri bekleniyor

> Bu rapor, depodaki kod ve 17 Aralık 2026'ya kadar sohbet içinde doğrulanan gerçek cihaz testlerini esas alır. Simüle veriler, canlı donanım ölçümleri ve henüz gerçek ortamda sınanmamış yeni geliştirmeler birbirinden ayrılmıştır.

---

## Özet

SmartLibrary kütüphane ve çalışma salonlarında masa kullanımını görünür kılmayı hedefleyen IoT tabanlı bir prototiptir. Bir fiziksel masadaki ESP32; LD2410C mmWave varlık sensöründen, DHT22 sıcaklık/nem sensöründen ve LDR ışık ölçümünden veri alır. Sensör verileri Wi-Fi üzerinden HTTP JSON ile Go/Gin backend'e gönderilir, PostgreSQL'e yazılır, React web arayüzünde mobil/masaüstü görüntülenir. Geniş ölçekli çalışma senaryosunu göstermek için 29 ek masa sunucu tarafında simüle edilir. Gerçek masa A-1, simüle masalar A-2…C-10 olarak ayrılmıştır.

Masa durumunun dört temel kullanıcı görünümü vardır: boş (yeşil), sensör veya check-in onayı bekleyen (sarı), onaylanmış dolu (kırmızı), kısa süreli ayrılma (sarı). Cihaz uzun süre veri göndermezse masa **çevrimdışı** sayılır ve güvenli biçimde boş önerilerinden çıkarılır. Yeni sürümde kullanıcı adı/şifreli hesaplar, masa QR sayfasından check-in/out ve ayrılmanın 30. dakikasında panel içi uyarı mekanizması eklenmiştir. Canlı entegrasyon önceki sürümde doğrulanmış olup yeni oturum/LED sürümü için son kabul testi gereklidir.

**Anahtar sözcükler:** IoT, ESP32, mmWave, PostgreSQL, gerçek zamanlı arayüz, QR, sensör durum makinesi, veri analitiği.

## 1. Problem ve hedef kullanıcılar

Çalışma alanlarında kullanıcılar boş masa ararken zaman kaybedebilir, masalar kısa aralarda hâlâ kullanımda olmasına rağmen boş sanılabilir ve yöneticiler kapasiteyi nesnel verilere dayandırmakta zorlanabilir. SmartLibrary; öğrencilere uygun masa önerileri, son ölçülen ortam koşulları ve masa durumları; yöneticilere toplam kullanımı ve zaman içindeki yoğunluğu gösterir.

Ölçülebilir prototip hedefleri: fiziksel varlığı algılamak, masayı yanlış yeşil göstermemek, internet protokolü ile veri alışverişini çalıştırmak, 1 gerçek + 29 simüle masayı ayrı göstermek, telefonla QR sayfası açmak ve temel analitik üretebilmektir. Ticari ürün veya kapsamlı kampüs SSO çözümü hedeflenmemektedir.

## 2. Sistem mimarisi

```mermaid
flowchart LR
  S[LD2410C / DHT22 / LDR] --> E[ESP32 + RGB LED]
  E -- Wi-Fi / HTTP JSON --> G[Go Gin API]
  G --> P[(PostgreSQL)]
  P --> G
  SIM[29 sanal masa simülatörü] --> G
  M[iPhone / masaüstü React] <-- GET /api --> G
  QR[A-1 basılı QR] --> M
  U[Kullanıcı hesabı + check-in] --> G
```

ESP32 ham ölçümü yaklaşık 5 saniyede bir POST eder; backend son ölçüm, durumu ve oturum geçmişini PostgreSQL'de tutar. React masa listesini yaklaşık 10 saniyede bir yeniler; kullanıcı oturumları ayrı tabloda saklanır. Simülatörün her 10 saniyedeki ölçümleri gerçek telemetriden `is_simulated` alanıyla ayrılır. Backend, ESP32'ye geri döndürdüğü `display_status` ile LED'in panelle uyumlu olmasını sağlar.

### UML bileşen ve etkileşim diyagramı

```mermaid
sequenceDiagram
  participant R as LD2410C
  participant E as ESP32
  participant B as Go Backend
  participant D as PostgreSQL
  participant P as React / iPhone
  R->>E: OUT varlık sinyali
  E->>B: POST /api/desks/telemetry
  B->>D: Telemetri ve sensör oturumu
  B-->>E: 204 No Content
  E->>B: GET /api/desks/1
  B-->>E: display_status
  E->>E: LED renk güncelle
  P->>B: GET /api/desks/1
  B-->>P: Masa + sensör değerleri
  P->>B: POST /api/desks/1/checkin (Bearer)
  B->>D: Tek aktif kullanıcı kontrolü
  B-->>P: Kullanıcı check-in kaydı
```

## 3. Donanım ve bağlantılar

| Donanım | Bağlantı | Ölçüm / görev |
|---|---|---|
| ESP32 DevKit / NodeMCU-32S | Wi-Fi 2.4 GHz | Telemetri, LED ve sensör okuma |
| HLK-LD2410C mmWave OUT | GPIO33; 5V; ortak GND | İnsan varlığı |
| DHT22 (3 pin modül) | DATA GPIO4; 3V3; GND | °C ve bağıl nem |
| LDR + 10 kΩ bölücü | 3V3–LDR–GPIO34–10 kΩ–GND | 12-bit ham ADC, lux değil |
| Ortak anot RGB LED | Ortak 3V3; R GPIO25, G GPIO26, B GPIO27 | Masa rengi; her kanalda 220 Ω direnç |
| Breadboard / jumper | Ortak besleme/GND | Prototipleme |

Fritzing üzerinde aynı pin dizilimiyle breadboard bağlantı çizimi yapılmalıdır. Repo içindeki `docs/FRITZING_PIN_BAGLANTILARI.md` eksiksiz pin/direnç listesi ve denetim planı içerir; **.fzz native Fritzing çizimi ayrıca gerçek bağlantıyla doğrulanmalıdır**. Radar beslemesi 5V, DHT22 3.3V; GPIO33 girişinin güvenli lojik seviyesi ilgili OUT kartının gerçek spesifikasyonuna göre kontrol edilmelidir. Common-anode LED'de LOW renk kanalını açar.

## 4. Çalışma yöntemi / masa durum makinesi

```mermaid
stateDiagram-v2
  [*] --> Empty
  Empty --> Pending: Radar 2 sn varlık görür
  Pending --> OccupiedSensor: Backend 30 sn doğrular
  OccupiedSensor --> OccupiedUser: QR sayfasında kullanıcı check-in'i
  OccupiedUser --> Grace: Radar ayrılma algılar
  Grace --> OccupiedUser: Kısa sürede geri dönüş
  Grace --> Empty: Sensör grace 10 dk biter, check-in yok
  OccupiedUser --> Empty: Kullanıcı checkout + sensör yok
```

Buradaki şema **görünüm/etkileşim akışıdır**. Veritabanındaki sensör durumu yalnızca `empty/occupied/grace` değerlerini saklar. `pending` arayüzde ve LED'de sensör veya kullanıcı onayının beklenmesiyle oluşur; `offline` son veri zamanının `STALE_AFTER=2m` eşiğini geçmesiyle türetilir. `CHECKIN_REQUIRED=true` iken gerçek masada yalnızca aktif kimlikli check-in + onaylı sensör doluluğu kırmızı gösterilir. Simüle masalar için kullanıcı check-in zorunlu değildir.

Güvenlikli tercih: bağlantı kaybolduğunda masa boş önerilmez; cihaz LED'i belirsizlikte sarı yanar. Sensöre bağlı 10 dakikalık grace ile **kullanıcı hesabına bağlı 30 dakikalık uyarı birbirinden farklıdır**. Kullanıcı check-in'i otomatik iptal edilmez.

## 5. Yazılım ve veri modeli

Backend Go 1.25.x, Gin, pgx ve PostgreSQL kullanır. Veritabanı migration dosyaları ilk çalıştırmada uygulanır. `desks` masaların anlık durumunu, `telemetry` ham ölçümleri, `sessions` sensör-türetilmiş çalışmaları saklar. `app_users`, `auth_tokens` ve `user_checkins` yeni kimlikli kullanıcı akışına ayrılmıştır. `auth_tokens` düz token saklamaz; SHA-256 özet ve son kullanma tarihi tutar. Parolalar bcrypt ile hash edilir. Tek aktif kullanıcı/tek aktif masa kuralı PostgreSQL kısmi UNIQUE indeksleriyle korunur.

| HTTP | Yol | İşlev |
|---|---|---|
| POST | /api/desks/telemetry | Sensör verisi, başarılı 204 |
| GET | /api/desks | 30 masa, durum, simülasyon ayrımı |
| GET | /api/desks/:id | Tek masanın canlı detayları |
| GET | /api/desks/:id/sessions | Sensör kaynaklı oturumlar |
| GET | /api/analytics/usage | Günlük/haftalık analitik |
| POST | /api/auth/register, /api/auth/login | Kullanıcı kimliği |
| GET | /api/me/checkin | Kullanıcı oturumu ve ayrılma uyarısı |
| POST | /api/desks/:id/checkin, /checkout | QR sayfasından kullanım onayı |
| GET | /healthz | Backend/veritabanı sağlık |

Kullanıcılar yalnızca `occupied` sensör onayına ulaşmış, güncel ölçümü olan gerçek masaya check-in yapabilir; simüle masaya gerçek kullanıcı oturumu açılmaz. QR URL kimlik doğrulaması sağlamaz, yalnızca doğru masa sayfasına yönlendirir.

## 6. Mobil arayüz ve PWA

React + TypeScript + Vite + Material UI ile öğrenci paneli, renkli harita, ortam uygunluk puanı, masa detayları ve yönetici grafikleri hazırlanmıştır. iPhone'dan aynı yerel ağ üzerinden masa detaylarına erişim canlı testte doğrulanmıştır. A-1 QR örneği `FRONTEND/public/qr/masa-1-demo.svg` dosyasındadır; yerel IP değişirse `tools/generate_qr.py` ile yeniden üretilir.

PWA manifest, uygulama ikonu ve service worker yalnızca uygun güvenli bağlamda aktif edilir. **Sensör API yanıtları önbelleğe alınmaz**. Yerel ağ HTTP ortamında tam yüklenebilir PWA özelliği garanti edilmez; iPhone'da ana ekrana kısayol ekleme alternatifidir.

## 7. Test planı ve gözlemler

| Test | Kanıt / durum |
|---|---|
| ESP32 sensör okumaları (LD2410C, DHT22, LDR) | Gerçek cihaz seri monitöründe doğrulandı |
| HTTP 204 telemetri | Seri monitörde art arda başarılı POST görüldü |
| PostgreSQL / GET /api/desks/1 | Gerçek A-1 sıcaklık/nem/ışık ve occupied göründü |
| 30 masalık API | 1 gerçek + 29 sanal masa JSON çıktısında doğrulandı |
| React masa haritası | Masa A-1 kırmızı, yönetici grafikleri açık görüldü |
| iPhone mobil detay | A-1 sayfası ve grace->occupied dönüşü görüldü |
| Yeni QR kullanıcı check-in ve 30 dk uyarı | Kod ve otomatik test; **fiziksel kabul testi bekleniyor** |
| Yeni LED sarı/yeşil/kırmızı senkronizasyonu | Firmware hazır; **yeniden ESP32'ye yüklenip test edilmeli** |
| İki kullanıcının aynı masayı seçme yarışı | DB UNIQUE indeks + entegrasyon testi |
| Ağ kesintisi | Backend offline alanı, LED güvenli sarı; **gerçek ağ kesintisi testi bekleniyor** |

Önceki canlı ölçüm örnekleri: ~26.2°C, %36.2 nem, ADC ~3289, HTTP 204; masanın canlı durum değişimi API'de doğrulanmıştır. Bu değerler örnektir, sabit çalışma koşulları değildir. Otomatik CI testleri ile gerçek fiziksel testleri eşdeğer saymıyoruz.

## 8. Business Model Canvas

| Blok | SmartLibrary önerisi |
|---|---|
| Müşteri segmentleri | Üniversite kütüphaneleri, etüt salonları, kurum çalışma alanları |
| Değer önerisi | Boş masa bulma süresini ve kapasite belirsizliğini azaltma; güvenli durum gösterimi |
| Kanallar | Üniversite BT birimi, kampüs pilotu, kurum satışları |
| Müşteri ilişkileri | Kurulum, destek, pilot eğitim, raporlama |
| Gelir akışları | Kurulum/cihaz bedeli; isteğe bağlı yazılım bakım/lisansı |
| Temel kaynaklar | ESP32 prototip, sensörler, backend, panel, sensör telemetrisi |
| Temel faaliyetler | Montaj, kalibrasyon, altyapı, izleme, bakım, veri analizi |
| Temel ortaklar | Kütüphane idaresi, sensör/elektronik tedarikçileri, kampüs BT |
| Maliyet yapısı | Sensör ve PCB, kurulum, sunucu/barındırma, bakım, güvenlik, destek |

MVP ticari bir ürün değildir. Gerçek müşteri görüşmesi/fiyatlandırma yapılmadığından gelir modeli varsayımsaldır.

## 9. Örnek maliyet tablosu

| Kalem | Tahmini TL |
|---|---:|
| ESP32 DevKit | 355.90 |
| LD2410C mmWave | 669.50 |
| DHT22 | 152.31 |
| LDR + direnç | 25.00 |
| RGB LED + dirençler | 35.00 |
| Breadboard + jumper | 175.00 |
| QR çıktı | 10.00 |
| **Toplam örnek malzeme maliyeti** | **1422.71** |

**Uyarı:** Bunlar önceki örnek araştırmaya dayanan tahmini fiyatlardır; satın alma faturası, güncel piyasa teklifleri, KDV/kargo ve işçilik değildir. Gerçek maliyet teslimde faturalarla doğrulanmalıdır.

## 10. Büyük veri (Big Data) ölçeklenebilirlik önerisi

Tek masadan 5 saniyede bir veri gelirse 24 saatte 17.280 kayıt üretilir.
**1.000 masa × 17.280 = 17.280.000 ölçüm/gün.**
Ortalama 200 byte veri/kayıt varsayımıyla yaklaşık 3,46 GB/gün ham veri
oluşur; veritabanı indeksleri, JSON boyutu ve çoğaltma maliyetleri ayrıca
hesaplanmalıdır. Bu bir **gelecek kapasite senaryosu**, şu anki prototip yükü değildir.

Önerilen hedef mimari: ESP32 → MQTT broker / güvenilir mesaj kuyruğu →
gerçek zamanlı tüketici → PostgreSQL/TimescaleDB zaman serisi tabloları →
günlük özetler / arşiv → dashboard. Toplama katmanında parti işlem,
retention/partitioning, indeks ve cihaz yetkilendirmesi gerekir.
Çıkarılabilecek öngörüler: saatlik ve dönemlik yoğunluk, alan planlaması,
çevresel konfor, arızalı sensör saptama, bakım planlama. Kullanıcı kimliği ve
hareket verisi işleniyorsa KVKK ile saklama süresi ve anonimleştirme önemli
tasarım koşullarıdır. Büyük veri altyapısının tamamı prototipte kurulmamıştır.

## 11. Güvenlik, etik ve sınırlılıklar

- Kişisel hesap/parola veri akışı güvenilir LAN prototipiyle sınırlıdır; HTTP internet yayını için uygun değildir. HTTPS, rate limiting, hesap doğrulama, idari yetkilendirme ve cihaz sırrı zorunludur.
- Statik QR başkası tarafından kopyalanabilir; okutmak konum kanıtı değildir. Sensör kontrolü kötüye kullanımı tamamen önlemez.
- Radar yalnızca varlık tespiti içindir; kişi kimliğini belirlemez. Yanlış pozitif/negatifler kalibrasyonla azaltılmalıdır.
- LDR ham ADC değeri lux değildir. Çalışma uygunluk puanı örnek mühendislik kuralıdır, kalibre edilmiş bilimsel ölçek değildir.
- 29 simüle masa analitiklerin çoğunu oluşturabilir; bu değerler gerçek kullanıcı davranışı gibi sunulmamalıdır.
- Ağ kesintisi/LED testleri ve yeni check-in protokolü için canlı doğrulama gerekmektedir.

## 12. İş bölümü ve kapanış

**1. kişi:** Donanım montajı, ESP32, LD2410C kalibrasyonu, kablolama, fiziksel demo ve Fritzing doğrulama.  
**2. kişi:** Go/Gin API, PostgreSQL, sensör durum makinesi, kullanıcı check-in, test ve Big Data anlatımı.  
**3. kişi:** React mobil panel, QR sayfası, PWA, kullanıcı akışları, grafikler ve Business Model Canvas.  
**Ortak:** Son entegrasyon, ekran kayıtları, rapor düzenleme ve savunma.

Sonuç olarak SmartLibrary'in fiziksel veri alışverişi, veritabanı ve mobil gösterimi doğrulanmış bir prototipi vardır. QR ile kimlikli kullanım, uyarı, çevrimdışı durumun güvenli sunumu ve dokümantasyon eklenmiştir; bu yeni işlevlerin son fiziksel kabul testleri tamamlandıktan sonra proje savunmasında hazır olarak gösterilmelidir.

## Kaynaklar ve proje içi dokümantasyon

1. Espressif Systems, *ESP32 Arduino Core Documentation*: https://docs.espressif.com/projects/arduino-esp32/en/latest/
2. Go, *Go Documentation*: https://go.dev/doc/
3. PostgreSQL, *PostgreSQL Documentation*: https://www.postgresql.org/docs/
4. React, *React Reference*: https://react.dev/reference/react
5. Gin, *Gin Web Framework*: https://gin-gonic.com/
6. Proje kaynakları: `API_SOZLESMESI.md`, `BACKEND/README.md`, `FIRMWARE/README.md`, `FRONTEND/README.md`, `docs/QR_VE_MOBIL_KURULUM.md`.
