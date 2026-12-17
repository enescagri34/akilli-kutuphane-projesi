# SmartLibrary Frontend

React + TypeScript + Vite + Material UI. Öğrenci masa haritası, masa detay sayfası
ve yönetici analitik paneli içerir.

## Çalıştırma (Windows PowerShell)

```powershell
cd FRONTEND
npm ci
npm run dev
```

Vite uygulamasını terminalde görünen yerel adresten açın.
`/api` istekleri `vite.config.ts` tarafından **http://localhost:8080**
adresindeki Go backend'e yönlendirilir.

**Varsayılan: gerçek backend.** Önce `BACKEND/README.md` içindeki
PostgreSQL + API sunucusunu çalıştırın. Masa 1 henüz ESP32'den ölçüm
almadıysa sensör alanları ve son ölçüm zamanı `—` olarak görünür;
ölçüm gelmemiş masalar çalışma puanına göre önerilmez.

Backend olmadan yalnızca ekranları görmek için `FRONTEND/.env.local`
oluşturun:

```dotenv
VITE_USE_MOCK=true
```

Bu ayar değiştiğinde Vite geliştirme sunucusunu yeniden başlatın.
`VITE_USE_MOCK=false` veya değişkenin hiç tanımlanmaması gerçek API'yi
kullanır. Mock modu gerçek sensör verisi değildir.

```powershell
npm run build
npm run lint
```

## Yeni mobil işlevler

- Basılı QR koddan `/masa/1` sayfası açılır. IP değişirse
  `tools/generate_qr.py` ile QR'ı yeniden üretin.
- Öğrenci kayıt/giriş işlemleri, check-in/checkout, 30 dakikalık ayrılma
  **panel uyarısı** uygulamada bulunur. Kullanıcı oturumları sensörden
  türetilen otomatik oturumlardan ayrıdır.
- PWA manifest ve service worker sadece güvenli bağlamda etkinleşir;
  HTTP LAN'da tam PWA garantisi yoktur.
- Check-in ve LED renk geçişlerinin son fiziksel kabul testi gerekir.
- Yönetici paneli demoda herkese açıktır; HTTPS/rol yönetimi/rate limiting
  internet üzerinden kullanılmadan önce zorunlu geliştirmelerdir.

## Masa renkleri ve uygunluk

Backend `status` alanında `empty / occupied / grace` tutar. Liste ve
detay API'si ayrıca `display_status` döndürür:

- 🟢 `empty`: sensör boş; masa önerilebilir.
- 🟡 `pending`: sensör kişi algıladı, 30 sn doğrulaması bekleniyor.
  Kullanıcı girişi yapıldığı anlamına **gelmez**.
- 🔴 `occupied`: 30 sn varlık doğrulandı.
- 🟡 `grace`: kişi kısa süreli ayrıldı, masa hâlâ kullanılamaz.
- ⚫ `offline`: uzun süre veri alınmıyor, masa güvenlik için önerilmez.

Öğrenci haritası, detay sayfası, öneri sistemi ve yönetici/öğrenci
sayaçları aynı `display_status` değerini kullanır. Sadece `empty`
masalar önerilir. `is_simulated` alanı gerçek ESP32 ve simülasyonu
ayırt etmek için gösterilir. `CHECKIN_REQUIRED=true` ile gerçek masada
sarıdan kırmızıya geçmek için sensör + kullanıcı check-in'i gereklidir.

Geliştirme testleri: `npm test`, `npm run build`, `npm run lint`.
