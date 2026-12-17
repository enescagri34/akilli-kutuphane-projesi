import type { Desk } from '../types/desk'
import { getStudyScore, hasMeasurements } from './score.ts'
import { countDesks, isDeskAvailable } from './deskAvailability.ts'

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
    return countDesks(zoneDesks).unavailableRate
  }

  return desks
    .filter((d) => isDeskAvailable(d) && hasMeasurements(d))
    .map((desk) => {
      const score = getStudyScore(desk)
      const rate = zoneRate(desk.zone)
      return { desk, score, zoneRate: rate, rank: score - rate * 0.3 }
    })
    .sort((a, b) => b.rank - a.rank)
}
