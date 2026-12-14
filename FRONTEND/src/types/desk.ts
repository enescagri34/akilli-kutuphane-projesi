// Backend'den gelecek masa verisinin şekli (GET /api/desks)
// empty: boş, occupied: dolu, grace: kişi kısa süreliğine ayrıldı
export type DeskStatus = 'empty' | 'occupied' | 'grace'

export interface Desk {
  id: number
  zone: string          // bölge: A, B, C
  desk_number: string   // örn: A-3
  status: DeskStatus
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
