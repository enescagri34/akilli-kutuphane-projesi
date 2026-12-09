import type { AdminAnalytics, HourlyOccupancy } from '../types/analytics'

function seeded(seed: number) {
  let s = seed
  return () => {
    s = (s * 9301 + 49297) % 233280
    return s / 233280
  }
}

const pad = (n: number) => String(n).padStart(2, '0')

// Gün içinde öğleden sonra zirve yapan gerçekçi bir doluluk eğrisi üretir
export function getMockAnalytics(): AdminAnalytics {
  const r = seeded(new Date().getDate()) // her gün farklı, gün içinde sabit

  const hourly: HourlyOccupancy[] = []
  for (let h = 8; h <= 22; h++) {
    const base = 20 + 65 * Math.exp(-((h - 15) ** 2) / 18)
    const occupancy = Math.max(0, Math.min(100, Math.round(base + (r() - 0.5) * 12)))
    hourly.push({ hour: `${pad(h)}:00`, occupancy })
  }
  const peak = hourly.reduce((a, b) => (b.occupancy > a.occupancy ? b : a))
  const peakH = parseInt(peak.hour)

  const zones = [
    { zone: 'A', hours: Math.round(110 + r() * 30) },
    { zone: 'B', hours: Math.round(90 + r() * 30) },
    { zone: 'C', hours: Math.round(60 + r() * 30) },
  ]
  const sorted = [...zones].sort((a, b) => b.hours - a.hours)

  const days = ['Pzt', 'Sal', 'Çar', 'Per', 'Cum', 'Cmt', 'Paz']
  const weekly = days.map((day, i) => ({ day, hours: Math.round((i >= 5 ? 150 : 260) + r() * 80) }))

  return {
    summary: {
      total_usage_hours: zones.reduce((sum, z) => sum + z.hours, 0),
      peak_hour: `${pad(peakH)}:00 – ${pad(peakH + 1)}:00`,
      avg_session_minutes: Math.round(60 + r() * 30),
      busiest_zone: sorted[0].zone,
      least_busy_zone: sorted[sorted.length - 1].zone,
    },
    hourly,
    zones,
    weekly,
  }
}
