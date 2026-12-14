import type { Desk } from '../types/desk'

// Değer ideal aralıktaysa 100, uzaklaştıkça düşen puan
function rangeScore(value: number | null, idealMin: number, idealMax: number, tolerance: number) {
  if (value === null || !Number.isFinite(value)) return 0
  if (value >= idealMin && value <= idealMax) return 100
  const diff = value < idealMin ? idealMin - value : value - idealMax
  return Math.max(0, Math.round(100 - (diff / tolerance) * 100))
}

// Ölçülmemiş bir masaya yapay olarak 0/100 puan vermeyelim.
export function hasMeasurements(desk: Desk): boolean {
  return [desk.temperature, desk.humidity, desk.light_raw].every(
    (value) => value !== null && Number.isFinite(value),
  )
}

export function getScoreParts(desk: Desk) {
  return {
    temperature: rangeScore(desk.temperature, 21, 24, 6),
    humidity: rangeScore(desk.humidity, 40, 60, 25),
    // Not: LDR bağlantısına göre ham değerin yönü değişebilir, donanımla birlikte kalibre edilecek
    light: rangeScore(desk.light_raw, 1500, 3500, 1500),
  }
}

// Çalışma Puanı (0–100). Gürültü sensörü olmadığı için: sıcaklık %40, ışık %40, nem %20
export function getStudyScore(desk: Desk) {
  const p = getScoreParts(desk)
  return Math.round(p.temperature * 0.4 + p.light * 0.4 + p.humidity * 0.2)
}
