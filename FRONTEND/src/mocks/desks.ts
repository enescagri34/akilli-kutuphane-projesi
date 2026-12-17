import type { Desk, DeskStatus } from '../types/desk'

// Mock verisinde de empty + presence dogrulama bekliyor olabilir.
const viewStatus = (status: DeskStatus, presence: boolean) =>
  status === 'empty' && presence ? 'pending' as const : status

// Backend hazır olana kadar kullanılan sahte veri: 3 bölge x 10 masa
const ZONES = ['A', 'B', 'C']
const DESKS_PER_ZONE = 10

const rand = (min: number, max: number) => min + Math.random() * (max - min)
const round1 = (n: number) => Math.round(n * 10) / 10

function randomStatus(): DeskStatus {
  const r = Math.random()
  if (r < 0.55) return 'occupied'
  if (r < 0.65) return 'grace'
  return 'empty'
}

let desks: Desk[] | null = null

function createDesks(): Desk[] {
  const list: Desk[] = []
  let id = 1
  for (const zone of ZONES) {
    for (let n = 1; n <= DESKS_PER_ZONE; n++) {
      const status = randomStatus()
      const presence = status === 'occupied' || (status === 'empty' && Math.random() < 0.1)
      list.push({
        id: id++,
        display_status: viewStatus(status, presence),
        is_simulated: id !== 2,
        checkin_active: false,
        zone,
        desk_number: `${zone}-${n}`,
        status,
        presence,
        temperature: round1(rand(20, 26)),
        humidity: Math.round(rand(35, 60)),
        light_raw: Math.round(rand(800, 3000)),
        last_seen: new Date().toISOString(),
      })
    }
  }
  return list
}

// Her çağrıda birkaç masanın durumu ve sensör değerleri biraz değişir
export function getMockDesks(): Desk[] {
  if (!desks) {
    desks = createDesks()
    return desks
  }
  desks = desks.map((desk) => {
    const status = Math.random() < 0.1 ? randomStatus() : desk.status
    const presence = status === 'occupied' || (status === 'empty' && Math.random() < 0.1)
    return {
      ...desk,
      status,
      presence,
      checkin_active: false,
      display_status: viewStatus(status, presence),
      temperature: round1((desk.temperature ?? 23) + rand(-0.2, 0.2)),
      humidity: Math.round((desk.humidity ?? 48) + rand(-1, 1)),
      light_raw: Math.round((desk.light_raw ?? 2000) + rand(-50, 50)),
      last_seen: new Date().toISOString(),
    }
  })
  return desks
}

// Tek bir masayı simülasyonu ilerletmeden bulur
export function findMockDesk(id: number): Desk | undefined {
  if (!desks) desks = createDesks()
  return desks.find((d) => d.id === id)
}
