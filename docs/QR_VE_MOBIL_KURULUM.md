# SmartLibrary — QR ve mobil kurulum

## Masa A-1: çalışan yerel demo

React uygulaması `http://172.20.10.3:5173` üzerinde çalışırken bu depodaki
`FRONTEND/public/qr/masa-1-demo.svg` dosyası **A-1 detay sayfasını** açar:
`http://172.20.10.3:5173/masa/1`.
Bu bir **örnek yerel ağ adresidir**; başka Wi-Fi'de IP farklı olabilir.

**Yeniden üretim:** bilgisayarın `ipconfig` ile güncel IPv4 adresini bulun.
```powershell
python -m pip install "qrcode[pil]"
python tools/generate_qr.py http://<BILGISAYAR_IPV4>:5173/masa/1
```
Çıktıdaki PNG'yi masaya basıp başka telefonla okutun. Karekod URL'si
kimlik/fiziksel konum doğrulaması değildir; paylaşılabilir.

Başlatma:
```powershell
cd BACKEND
docker compose up -d db
go run ./cmd/server
# ikinci terminal
cd ../FRONTEND
npm ci
npm run dev -- --host 0.0.0.0
```
Telefon ve bilgisayar aynı **erişilebilir** yerel ağda bulunmalı; iPhone
hotspotunda 2.4 GHz uyumluluk açılabilir. Windows Güvenlik Duvarında yalnızca
özel ağ için gerekli portlara izin verin. Vite `:5173` adresini ve backend
`:8080` adresini internete doğrudan açmayın. QR baskısı IP değişince güncellenmelidir.

## Kullanıcı check-in testi

1. Önce Go backend'i güncel sürümde çalıştırın, migration `002_user_checkins` uygulanır.
2. A-1'de oturun; LED sarı, `display_status=pending`.
3. QR okutun, `Hesap oluştur` ya da `Giriş yap` alanından oturum açın.
4. Yaklaşık 30 saniye kesintisiz algılama sonunda `Masayı kullanmaya başla` seçin.
5. Backend aynı masa için yalnızca tek aktif kullanıcı girişine izin verir.
   Sonraki API senkronizasyonunda `display_status=occupied`, LED kırmızı.
6. Ayrılınca sarı/grace, kullanıcı panelinde ayrılma süresi izlenir.
   `WARNING_AFTER=30m` geçince **panel içi** uyarı gösterilir; push/SMS yoktur.
7. İşiniz bitince `Masadan çıkış yap` butonuna basın.

**Güvenlik:** LAN demosunda HTTP üzerinden oturum açma bilgileri şifresiz
taşınır. Güvenilir izole ağ kullanın, gerçek parolalarla giriş yapmayın.
İnternet dağıtımından önce TLS, rate limiting, hesap doğrulama, kullanıcı/rol
yetkileri ve QR için fiziksel erişim kanıtı eklenmelidir. Şu anda backend
yönetici analitiğini herkese sunar; sunum amaçlıdır.

## PWA

Manifest, uygulama simgesi ve service worker eklendi. Service worker yalnızca
HTTPS veya localhost gibi güvenli bağlamlarda çalışır; iPhone hotspotunun
sıradan HTTP LAN adresinde tam PWA kurulumu garantisi yoktur. Safari'nin
`Paylaş → Ana Ekrana Ekle` yöntemiyle kısayol eklenebilir.
Service worker **/api yanıtlarını önbelleğe almaz**, çünkü eski masa durumu
göstermek güvenli olmaz. Backend çevrimdışıyken masa durumu okunamaz.

## Doğrulanacaklar
- iPhone kamera ile basılı karekodun doğru masayı açması.
- Biri ilk oturduğunda sarı; girişten sonra kırmızı.
- Ayrılınca sarı; geri dönünce kırmızı; çıkış/boşalma yeşil.
- Ağ kesilince panelde çevrimdışı, LED'de güvenli sarı.
- Aynı masada ikinci kullanıcının girişinin reddi.
