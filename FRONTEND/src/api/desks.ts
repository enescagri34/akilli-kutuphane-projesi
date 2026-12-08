import { useQuery } from '@tanstack/react-query'
import type { Desk } from '../types/desk'
import { getMockDesks } from '../mocks/desks'

// Backend hazır olunca bunu false yapacağız
const USE_MOCK = true

async function fetchDesks(): Promise<Desk[]> {
  if (USE_MOCK) return getMockDesks()
  const res = await fetch('/api/desks')
  if (!res.ok) throw new Error('Masa bilgileri alınamadı')
  return res.json()
}

export function useDesks() {
  return useQuery({
    queryKey: ['desks'],
    queryFn: fetchDesks,
    refetchInterval: 10_000, // 10 saniyede bir yenile
  })
}
