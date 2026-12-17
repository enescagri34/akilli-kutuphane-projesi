import test from 'node:test'
import assert from 'node:assert/strict'
import type { Desk, DeskDisplayStatus } from '../src/types/desk.ts'
import { countDesks, isDeskAvailable } from '../src/utils/deskAvailability.ts'
import { rankDesks } from '../src/utils/recommend.ts'

function desk(id: number, display_status: DeskDisplayStatus, overrides: Partial<Desk> = {}): Desk {
  return {
    id,
    zone: id < 4 ? 'A' : 'B',
    desk_number: `A-${id}`,
    status: display_status === 'pending' || display_status === 'offline' ? 'empty' : display_status,
    display_status,
    is_simulated: id !== 1,
    checkin_active: display_status === 'occupied',
    presence: display_status === 'pending' || display_status === 'occupied',
    temperature: 23,
    humidity: 50,
    light_raw: 2400,
    last_seen: '2026-12-17T01:00:00Z',
    ...overrides,
  }
}

test('unavailable includes pending, occupied and grace without calling pending occupied', () => {
  const desks = [desk(1, 'empty'), desk(2, 'pending'), desk(3, 'occupied'), desk(4, 'grace'), desk(5, 'offline')]
  const stats = countDesks(desks)
  assert.deepEqual(stats, {
    total: 5, empty: 1, pending: 1, occupied: 1, grace: 1, offline: 1,
    unavailable: 4, unavailableRate: 80,
  })
  assert.equal(isDeskAvailable(desks[0]), true)
  for (const d of desks.slice(1)) assert.equal(isDeskAvailable(d), false)
})

test('pending is omitted from recommendations and contributes to zone occupancy', () => {
  const desks = [
    desk(1, 'empty'), desk(2, 'pending'), desk(3, 'grace'),
    desk(4, 'occupied'), desk(5, 'empty'),
  ]
  const ranked = rankDesks(desks)
  assert.deepEqual(ranked.map((item) => item.desk.id).sort(), [1, 5])
  assert.equal(ranked.find((item) => item.desk.id === 1)?.zoneRate, 67)
  assert.equal(ranked.find((item) => item.desk.id === 5)?.zoneRate, 50)
})

test('empty results and never-measured desks are handled safely', () => {
  assert.deepEqual(countDesks([]), {
    total: 0, empty: 0, pending: 0, occupied: 0, grace: 0, offline: 0,
    unavailable: 0, unavailableRate: 0,
  })
  assert.equal(rankDesks([desk(1, 'empty', { temperature: null })]).length, 0)
})

test('raw empty status must not make a pending desk available', () => {
  const pending = desk(1, 'pending', { status: 'empty', presence: true })
  assert.equal(isDeskAvailable(pending), false)
  assert.equal(rankDesks([pending]).length, 0)
})
