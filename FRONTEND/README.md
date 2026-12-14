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

## Henüz tamamlanmayan modüller

NFC etiketinden başlatılan kullanıcı doğrulamalı check-in/check-out ve
30 dakikalık ayrılma uyarıları **henüz uygulanmadı**. Gösterilen çalışma
oturumları şu anda sensör varlığına bağlı backend oturumlarıdır.
