// Backend'den gelecek masa verisinin şekli (GET /api/desks)
// empty: boş, occupied: dolu, grace: kişi kısa süreliğine ayrıldı
export type DeskStatus = 'empty' | 'occupied' | 'grace'

// API'nin gorunum durumu. pending = empty + presence:true (sensor onay sureci).
// Kullanici girisi/check-in yapildigi anlamina gelmez.
export type DeskDisplayStatus = DeskStatus | 'pending' | 'offline'

export interface Desk {
  id: number
  zone: string          // bölge: A, B, C
  desk_number: string   // örn: A-3
  status: DeskStatus
  display_status: DeskDisplayStatus // Backend tarafindan hesaplanan masa gorunumu
  is_simulated: boolean // Masa gercek ESP32 mi yoksa simulator mu?
  checkin_active: boolean // Masada kimlikli aktif check-in var mi?
  presence: boolean     // sensör şu an insan algılıyor mu
  temperature: number | null  // °C; ilk okuma yoksa null
  humidity: number | null     // %
  light_raw: number | null    // LDR ham ADC (0–4095)
  last_seen: string | null    // henüz veri yoksa null
}

// Bir masadaki çalışma oturumu (GET /api/desks/:id/sessions)
export interface StudySession {
  id: number
  desk_id: number
  started_at: string
  ended_at: string | null // null: oturum hâlâ devam ediyor
  duration_minutes: number
}
