import type { Desk } from '../types/desk'
import { getStudyScore, hasMeasurements } from './score'

export interface RankedDesk {
  desk: Desk
  score: number    // Çalışma Puanı
  zoneRate: number // bölgenin doluluk yüzdesi
  rank: number     // sıralama değeri
}

// Boş masaları bul → Çalışma Puanına bak → bölge yoğunluğuna bak → sırala
export function rankDesks(desks: Desk[]): RankedDesk[] {
  const zoneRate = (zone: string) => {
    const zoneDesks = desks.filter((d) => d.zone === zone)
    const busy = zoneDesks.filter((d) => d.status !== 'empty').length
    return Math.round((busy / zoneDesks.length) * 100)
  }

  return desks
    .filter((d) => d.status === 'empty' && hasMeasurements(d))
    .map((desk) => {
      const score = getStudyScore(desk)
      const rate = zoneRate(desk.zone)
      return { desk, score, zoneRate: rate, rank: score - rate * 0.3 }
    })
    .sort((a, b) => b.rank - a.rank)
}
