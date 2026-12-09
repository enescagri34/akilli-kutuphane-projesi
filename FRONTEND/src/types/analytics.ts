// Yönetici paneli istatistikleri (backend ile şekli birlikte netleştirilecek)
export interface AnalyticsSummary {
  total_usage_hours: number    // bugün tüm masaların toplam kullanım süresi
  peak_hour: string            // en yoğun saat aralığı, örn: "14:00 – 15:00"
  avg_session_minutes: number  // ortalama oturum süresi
  busiest_zone: string
  least_busy_zone: string
}

export interface HourlyOccupancy {
  hour: string      // "08:00"
  occupancy: number // %
}

export interface ZoneUsage {
  zone: string
  hours: number
}

export interface DailyUsage {
  day: string
  hours: number
}

export interface AdminAnalytics {
  summary: AnalyticsSummary
  hourly: HourlyOccupancy[]
  zones: ZoneUsage[]
  weekly: DailyUsage[]
}
