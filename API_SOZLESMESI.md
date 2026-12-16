# API Sözleşmesi (Frontend ↔ Backend)

Frontend bu adreslere istek atar. Backend varsayılan olarak **http://localhost:8080** üzerinde çalışmalı
(frontend, `/api` ile başlayan istekleri buraya yönlendiriyor; bu yüzden CORS ayarı gerekmez).

**Genel kurallar**
- Alan adları `snake_case` (örn: `desk_number`, `last_seen`).
- Tarih/saatler ISO 8601 formatında (örn: `2026-12-09T14:32:00Z`).
- Kalıcı masa durumu (`status`) üç değerden biri olmalı:
  - `empty` → boş
  - `occupied` → dolu (sensör insan algılıyor, 30 sn doğrulandı)
  - `grace` → kişi kısa süreliğine ayrıldı (10 dk bekleme süresi içinde)
- **Görünüm durumu** (`display_status`) `empty / pending / occupied / grace` değerlerinden biridir.
  `status=empty` ve `presence=true` ise `display_status=pending` döner.
  Bu, yalnızca 30 sn **sensör onayı** bekleyen kişiyi anlatır; kullanıcı girişini onaylamaz.
  Diğer durumlarda `display_status=status` olur.
- `is_simulated` alanı gerçek ESP32 masası (false) ile sanal masayı (true) ayırır.

---

## 1. ESP32 → Backend: Sensör verisi

`POST /api/desks/telemetry`

```json
{
  "desk_id": 1,
  "presence": true,
  "temperature": 23.8,
  "humidity": 47,
  "light_raw": 1680
}
```

`light_raw`: LDR'nin ham ADC değeri (0–4095), lux değil.

Backend notları:
- Başarılı istek `204` döner. Hatalı/aralık dışı veri `400`, olmayan masa `404`.
- `desk_id` ve `presence` zorunlu; `temperature`, `humidity`, `light_raw` sensör okunamadıysa gönderilmeyebilir.
- Backend'de `DEVICE_API_KEY` ayarlanırsa istekte `X-Device-Key` başlığı gerekir (varsayılan: kapalı).
- Masadan 2 dakika veri gelmezse varlık "yok" kabul edilir (masa grace → empty olur).

---

## 2. Tüm masalar

`GET /api/desks` → masa listesi

```json
[
  {
    "id": 1,
    "zone": "A",
    "desk_number": "A-1",
    "status": "occupied",
    "display_status": "occupied",
    "is_simulated": false,
    "presence": true,
    "temperature": 23.8,
    "humidity": 47,
    "light_raw": 1680,
    "last_seen": "2026-12-09T14:32:00Z"
  }
]
```

| Alan | Tip | Açıklama |
|---|---|---|
| `id` | sayı | Masa kimliği |
| `zone` | yazı | Bölge: `A`, `B`, `C` |
| `desk_number` | yazı | Ekranda görünen ad, örn: `A-1` |
| `status` | yazı | `empty` / `occupied` / `grace` (kalıcı sensör durumu) |
| `display_status` | yazı | `empty` / `pending` / `occupied` / `grace` (UI/öneri durumu) |
| `is_simulated` | true/false | `false` gerçek ESP32, `true` simülatör |
| `presence` | true/false | Sensör şu an insan algılıyor mu |
| `temperature` | sayı | °C |
| `humidity` | sayı | % |
| `light_raw` | sayı | LDR ham değeri |
| `last_seen` | tarih | Son veri zamanı |

Not: Gerçek masa sayısı az olacağı için backend 30 masaya tamamlayacak şekilde sanal masa üretebilir;
frontend gerçek ve simüle masaları `is_simulated` alanıyla ayrı etiketler.

Not: Bir masadan henüz hiç ölçüm gelmediyse (ör. ESP32 bağlanmadan önce masa 1) `temperature`,
`humidity`, `light_raw` ve `last_seen` alanları `null` olur. Frontend bu durumda "—" gibi bir değer göstermeli.

---

**Önemli kullanım kuralı:** Sadece `display_status=empty` olan masalar
kullanılabilir/önerilebilir. `pending`, `occupied` ve `grace`
durumlarında masa kullanıma kapalı sayılır. `pending` durumunda kalıcı
`status=empty` kalması 30 saniyelik doğrulama mantığının parçasıdır.

---

## 3. Tek masa

`GET /api/desks/:id` → yukarıdaki masa nesnelerinden **tek bir tanesi** (liste değil).

Masa yoksa `404`.

---

## 4. Masanın bugünkü çalışma oturumları

`GET /api/desks/:id/sessions` → **en yeni oturum en üstte** olacak şekilde liste

```json
[
  {
    "id": 12,
    "desk_id": 1,
    "started_at": "2026-12-09T13:05:00Z",
    "ended_at": null,
    "duration_minutes": 47
  },
  {
    "id": 11,
    "desk_id": 1,
    "started_at": "2026-12-09T10:10:00Z",
    "ended_at": "2026-12-09T11:40:00Z",
    "duration_minutes": 90
  }
]
```

`ended_at: null` → oturum hâlâ devam ediyor. Bu durumda `duration_minutes` şu ana kadar geçen süredir.

---

## 5. Yönetici paneli istatistikleri

`GET /api/analytics/usage`

```json
{
  "summary": {
    "total_usage_hours": 326,
    "peak_hour": "14:00 – 15:00",
    "avg_session_minutes": 77,
    "busiest_zone": "A",
    "least_busy_zone": "C"
  },
  "hourly": [
    { "hour": "08:00", "occupancy": 22 },
    { "hour": "09:00", "occupancy": 35 }
  ],
  "zones": [
    { "zone": "A", "hours": 128 },
    { "zone": "B", "hours": 104 },
    { "zone": "C", "hours": 94 }
  ],
  "weekly": [
    { "day": "Pzt", "hours": 290 },
    { "day": "Sal", "hours": 310 }
  ]
}
```

| Alan | Açıklama |
|---|---|
| `summary.total_usage_hours` | Bugün tüm masaların toplam kullanım süresi (saat) |
| `summary.peak_hour` | Bugünün en yoğun saat aralığı |
| `summary.avg_session_minutes` | Bugünkü ortalama oturum süresi (dakika) |
| `hourly` | Bugün 08:00–22:00 arası her saatin doluluk yüzdesi |
| `zones` | Bugün bölge başına toplam kullanım (saat) |
| `weekly` | Bu haftanın her günü için toplam kullanım (saat) |

---

## Frontend'de gerçek API'ye geçiş

Frontend varsayılan olarak **gerçek Go API** ile çalışır.
Sadece sahte verili demo için `FRONTEND/.env.local` içine
`VITE_USE_MOCK=true` yazın ve Vite'ı yeniden başlatın.
Bu ayar `FRONTEND/src/api/config.ts` dosyasında merkezî olarak okunur.
