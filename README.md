# SmartLibrary 📚

**IoT Tabanlı Akıllı Kütüphane Masa Doluluk Takibi ve Yönetim Sistemi**

> **BSM 313 – Nesnelerin İnterneti ve Uygulamaları** kapsamında, üç kişilik ekip tarafından geliştirilen dönem projesi.

## 📌 Proje Hakkında

SmartLibrary; kütüphane ve ortak çalışma alanlarındaki masaların doluluk durumunu algılayan, ortam koşullarını izleyen ve öğrencilerin masa kullanım süreçlerini web üzerinden yönetmesini hedefleyen bir IoT sistemidir.

İlk prototipte **1 gerçek akıllı masa** (ESP32 + sensörler + QR kodu) kurulacak; **29 simüle masa** ile toplam 30 masalık bir kütüphane senaryosu gösterilecektir. Simülasyon verileri, gerçek sensör ölçümlerinden açıkça ayrı tutulacaktır.

## 🎯 Hedefler

- Masaların insan varlığına göre **boş / dolu** durumlarını izlemek.
- Sıcaklık, nem ve ışık seviyelerini ölçmek.
- Öğrencilerin masadaki **QR koduni telefonla okutarak** ilgili masa sayfasına ulaşmasını sağlamak.
- Kullanıcı doğrulamasından sonra masa için ayrı bir check-in oturumu başlatmak ve sonlandırmak (yalnızca gerçek masa).
- Öğrenci masadan ayrıldığında **30 dakikalık** süreyi takip ederek kullanıcı panelinde uyarı oluşturmak (push bildirimi değil).
- Yönetici panelinde masa kullanım istatistiklerini ve ortam ölçümlerini görselleştirmek.
- Gerçek IoT verileri ile simüle edilmiş cihaz verilerini birlikte destekleyen bir sistem tasarlamak.

## 🧩 Kullanılacak Teknolojiler

| Katman | Teknoloji / Bileşen |
| --- | --- |
| Mikrodenetleyici | ESP32 DevKit |
| İnsan varlığı algılama | HLK-LD2410C mmWave sensör |
| Sıcaklık / nem | DHT22 (3 pinli modül) |
| Işık | LDR fotodirenç + 10 kΩ direnç |
| Masa durum ışığı | Ortak anot RGB LED + 220 Ω dirençler |
| Telefon ile masa tanımlama | Basılabilir QR kod (masa URL'si) |
| Gömülü yazılım | C/C++, Arduino IDE |
| İletişim | Wi-Fi, HTTP, JSON |
| Backend | Go (Golang), Gin Framework |
| Veritabanı | PostgreSQL |
| Frontend | React, TypeScript, Vite, Material UI |
| Dokümantasyon | UML, Fritzing, Business Model Canvas |

**Not:** QR kodu ESP32'ye bağlı değildir. Telefon QR'daki masa bağlantısını açar; masa oturumu backend tarafından yönetilir.

## 🏗️ Sistem Mimarisi

```text
                GERÇEK AKILLI MASA (Masa 01)
    +---------------------------------------------+
    | ESP32                                       |
    |  |-- LD2410C: insan varlığı                 |
    |  |-- DHT22: sıcaklık / nem                  |
    |  |-- LDR: ışık seviyesi                     |
    |  +-- RGB LED: masa durumu                   |
    +----------------------+----------------------+
                           | Wi-Fi / HTTP + JSON
                           v
    +---------------------------------------------+
    |               Go + Gin API                  |
    |   Telemetri | Masalar | Girişler | Uyarılar |
    +----------------------+----------------------+
                           |
                           v
    +---------------------------------------------+
    |                 PostgreSQL                  |
    +----------------------+----------------------+
                           |
                           v
    +---------------------------------------------+
    |       React Web Arayüzü (Mobil + Masaüstü)  |
    |       Öğrenci paneli / Yönetici paneli      |
    +---------------------------------------------+

    QR kodu (Masa 01) --[telefon URL açar]--> Web arayüzü
    29 sanal masa ---------[simüle telemetri]--> Go API
```

## 🔁 Temel Kullanım Senaryosu

1. ESP32, sensörlerden ölçüm alarak backend'e gönderir.
2. Sistem masanın fiziksel doluluk durumunu belirler.
3. Öğrenci QR koduni telefonuyla okutarak masanın web sayfasını açar.
4. Öğrenci giriş yaptıktan ve sensör en az 30 saniye varlık doğruladıktan sonra kullanıcı check-in'i oluşur; masa kırmızı olur.
5. Sensör insan varlığının kaybolduğunu algıladığında geçici ayrılma durumu başlar.
6. Ayrılma **30 dakika** sürerse aktif check-in sahibinin panelinde uyarı görünür.
7. Yönetici, kullanım istatistiklerini ve ortam verilerini web panelinden inceler.

> **Güvenlik sınırı:** Statik QR bağlantısı kopyalanabilir. QR okutma tek başına fiziksel konum veya kimlik kanıtı değildir. İlk sürümde hesap kontrolü ve sensör durumu birlikte değerlendirilecektir; güçlü fiziksel QR doğrulaması sonraki aşama konusudur.
>
> **Otomatik boşaltma:** Kullanıcı check-in'i 30 dakika sonunda otomatik kapatılmaz; panel içi uyarı gösterilir. Sensöre bağlı ayrı oturumun grace süresi 10 dakikadır. İkisi farklı kayıtlardır.

## 🗂️ Planlanan Proje Yapısı

```text
smartlibrary/
├── FIRMWARE/                # ESP32 Arduino kodu ve bağlantı rehberi
├── BACKEND/                 # Go + Gin API, PostgreSQL ve simülatör
├── FRONTEND/                # React + TypeScript uygulaması
├── docs/                    # İnceleme/rapor ve tasarım notları
└── README.md
```

Bu dizinler repodaki güncel yapıyı gösterir. Sensör telemetrisi ve simülatör backend içinde geliştirilmiştir.

## 🔌 Planlanan API Uç Noktaları

| Yöntem | Uç nokta | Açıklama |
| --- | --- | --- |
| `POST` | `/api/desks/telemetry` | ESP32'den sensör verisi almak |
| `GET` | `/api/desks` | Masaların durumlarını listelemek |
| `GET` | `/api/desks/:id` | Masa ayrıntılarını getirmek |
| `GET` | `/api/desks/:id/sessions` | Masanın sensörden türetilen oturumları |
| `GET` | `/healthz` | Backend ve veritabanı sağlık kontrolü |
| `GET` | `/api/analytics/usage` | Doluluk ve kullanım istatistiklerini getirmek |
| `POST` | `/api/auth/register`, `/api/auth/login` | Kullanıcı kaydı ve giriş |
| `GET` | `/api/me/checkin` | Kişisel oturum ve 30 dk ayrılma uyarısı |
| `POST` | `/api/desks/:id/checkin`, `/api/desks/:id/checkout` | Kimlikli masa girişi ve çıkışı |

### Örnek telemetri isteği

```json
{
  "desk_id": 1,
  "presence": true,
  "temperature": 23.8,
  "humidity": 47.0,
  "light_raw": 1680
}
```

Bu JSON, **güncel backend API'siyle uyumludur**. Güncel ve eksiksiz sözleşme için [API_SOZLESMESI.md](API_SOZLESMESI.md) dosyasını esas alın. `light_raw` kalibre edilmiş lux değeri değil, ADC ölçümüdür.

## 👥 Ekip ve Görev Dağılımı

| Sorumluluk | Yapılacaklar |
| --- | --- |
| **1. Kişi – Donanım ve IoT** | ESP32 kurulumu, sensör bağlantıları, firmware, Wi-Fi veri gönderimi, Fritzing çizimi |
| **2. Kişi – Backend ve Veritabanı** | Go + Gin API, PostgreSQL, oturum/doluluk algoritması, uyarılar, analitik |
| **3. Kişi – Frontend** | React mobil/masaüstü arayüzü, QR check-in sayfası, öğrenci/yönetici panelleri, grafikler |
| **Ortak** | Entegrasyon, test, UML, Business Model Canvas, rapor ve sunum |

## ✅ 17 Aralık 2026 güncel durum

- Gerçek ESP32 → Go API → PostgreSQL → React → iPhone veri akışı canlı testte çalışmıştır.
- 1 gerçek masa, 29 simüle masa, durum makinesi, grafikler ve öneriler mevcuttur.
- Kullanıcı şifreli hesapları, QR üzerinden erişilen sayfada check-in/out ve 30 dk panel uyarısı son sürüme eklenmiştir; **fiziksel uçtan uca yeniden test gereklidir**.
- Kırmızı LED için kullanıcı check-in + sensör doğrulaması gerekir (`CHECKIN_REQUIRED=true`).
- A-1 için demo QR ve IP değişirse QR üreten script: [QR mobil rehberi](docs/QR_VE_MOBIL_KURULUM.md).
- Son kaynak incelemesi ve rapor: [teslim raporu](docs/RAPOR_TESLIM_2026-12-18.md).

## 🛠️ Geliştirme ve Kurulum Planı

> Proje geliştirme aşamasındadır. Var olan backend için [BACKEND/README.md](BACKEND/README.md),
> ESP32 kurulumu için [FIRMWARE/README.md](FIRMWARE/README.md) dosyalarını kullanın.
> Aşağıdaki maddeler geliştirme/test planını gösterir.

1. Arduino IDE'de ESP32 bağlantısını, sensörleri ve seri monitör çıktısını doğrula.
2. LD2410C, DHT22, LDR ve RGB LED'i sırayla test et.
3. Go + Gin projesini ve PostgreSQL veritabanını oluştur.
4. `/api/desks/telemetry` uç noktasını örnek JSON ile test et.
5. React + Vite uygulamasını örnek masa verileriyle çalıştır.
6. ESP32 → Backend → PostgreSQL → React uçtan uca entegrasyonunu tamamla.
7. NTAG213 QR kodune masaya özel web bağlantısı yaz.
8. Check-in, çalışma oturumu ve 30 dakikalık panel uyarısını gerçek cihazla doğrula.
9. 29 simüle masa, grafikler, mobil görünüm ve test senaryolarını ekle.

## ✅ Geliştirme Kontrol Listesi

- [x] ESP32 seri bağlantı testi
- [x] LD2410C varlık algılama
- [x] DHT22 sıcaklık ve nem okuma
- [x] LDR ışık okuma
- [x] RGB LED masa durum gösterimi (ilk sürüm; yeni LED sürümü tekrar test edilmeli)
- [x] ESP32 Wi-Fi ve HTTP veri aktarımı
- [x] Go + Gin API ve PostgreSQL
- [x] React masa haritası ve mobil görünüm
- [x] Gerçek masa verisinin panelde gösterilmesi
- [ ] QR ile masa sayfasına erişim ve kullanıcı check-in (kod var, fiziksel test bekleniyor)
- [ ] Kullanıcı oturumu ve 30 dakika panel uyarısının canlı kabul testi
- [x] 29 sanal masa simülasyonu
- [ ] Son fiziksel testler ve native Fritzing (.fzz) dosyası
- [x] Kod testleri, UML, rapor, Business Model Canvas ve Big Data taslağı

## 🧪 Test Senaryoları

- İnsan sensörün önüne geçtiğinde masa durumu doğru değişiyor mu?
- Kullanıcı kısa süreli ayrıldığında yanlışlıkla yeni oturum açılıyor mu?
- Sensör bağlantısı kesildiğinde masa durumu güvenli biçimde **bilinmiyor** olarak ele alınıyor mu?
- QR kodu iPhone ve Android üzerinden masanın doğru sayfasını açıyor mu?
- Aynı masada eşzamanlı iki aktif oturum engelleniyor mu?
- 30 dakikalık ayrılma kuralı kısa test süresiyle simüle edilip doğrulanabiliyor mu?
- Gerçek ve simüle telemetri verileri birbirinden ayırt edilebiliyor mu?
- Mobil arayüz aynı Wi-Fi üzerindeki telefondan açılabiliyor mu?

## 📚 Proje Teslimi ve Gelecek Geliştirmeler

**Ders:** BSM 313 – Nesnelerin İnterneti ve Uygulamaları  
**Doküman teslim hedefi:** 18 Aralık 2026

Teknik rapor docs/RAPOR_TESLIM_2026-12-18.md içinde, ayrıca düzenlenebilir Word/PDF teslim kopyası hazırlanmıştır. Pin şeması ve Fritzing için netlist docs/FRITZING_PIN_BAGLANTILARI.md dosyasındadır; native .fzz ayrıca oluşturulmalıdır.

**Gelecek geliştirmeler:** PN532 ile uyumlu öğrenci kartı okuma, kriptografik NFC doğrulama, gerçek mobil push bildirimleri, MQTT ile çoklu cihaz haberleşmesi, otomatik masa serbest bırakma ve ileri analizler.

---

**Durum:** Çalışan prototip ve teslim hazırlığı; yeni check-in/QR sürümü için fiziksel kabul testi gereklidir.
