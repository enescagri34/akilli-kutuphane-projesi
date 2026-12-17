import type { Desk, DeskDisplayStatus } from '../types/desk'

// Tek gorunum sozlugu: masa haritasi, detay, istatistik ve oneriler
// backend'deki display_status ile ayni durumu kullanir.
export const DISPLAY_STATUS_INFO: Record<DeskDisplayStatus, {
  label: string
  bg: string
  text: string
  chip: 'success' | 'error' | 'warning' | 'default'
}> = {
  empty: { label: 'Boş', bg: 'success.main', text: 'common.white', chip: 'success' },
  pending: { label: 'Sensör onayı bekleniyor', bg: 'warning.main', text: 'rgba(0,0,0,0.87)', chip: 'warning' },
  occupied: { label: 'Dolu', bg: 'error.main', text: 'common.white', chip: 'error' },
  grace: { label: 'Kısa süreli ayrıldı', bg: 'warning.main', text: 'rgba(0,0,0,0.87)', chip: 'warning' },
  offline: { label: 'Veri alınamıyor', bg: 'grey.700', text: 'common.white', chip: 'default' },
}

export const STATUS_ORDER: DeskDisplayStatus[] = ['empty', 'pending', 'occupied', 'grace', 'offline']

export function isDeskAvailable(desk: Desk): boolean {
  return desk.display_status === 'empty'
}

export interface DeskCounts {
  total: number
  empty: number
  pending: number
  occupied: number
  grace: number
  offline: number
  unavailable: number
  unavailableRate: number
}

export function countDesks(desks: Desk[]): DeskCounts {
  const counts = { empty: 0, pending: 0, occupied: 0, grace: 0, offline: 0 }
  for (const desk of desks) {
    counts[desk.display_status] += 1
  }
  const total = desks.length
  const unavailable = total - counts.empty
  return { ...counts, total, unavailable, unavailableRate: total ? Math.round(unavailable / total * 100) : 0 }
}
