import { useQuery } from '@tanstack/react-query'
import type { Desk, StudySession } from '../types/desk'
import { getMockDesks, findMockDesk } from '../mocks/desks'
import { getMockSessions } from '../mocks/sessions'
import { USE_MOCK } from './config'

async function getJson<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`İstek başarısız: ${url}`)
  return res.json()
}

// Tüm masalar (GET /api/desks)
export function useDesks() {
  return useQuery({
    queryKey: ['desks'],
    queryFn: () => (USE_MOCK ? getMockDesks() : getJson<Desk[]>('/api/desks')),
    refetchInterval: 10_000,
  })
}

// Tek masa (GET /api/desks/:id)
export function useDesk(id: number) {
  return useQuery({
    queryKey: ['desks', id],
    enabled: Number.isInteger(id) && id > 0,
    queryFn: async () => {
      if (!USE_MOCK) return getJson<Desk>(`/api/desks/${id}`)
      const desk = findMockDesk(id)
      if (!desk) throw new Error('Masa bulunamadı')
      return desk
    },
    refetchInterval: 10_000,
  })
}

// Masanın çalışma oturumları (GET /api/desks/:id/sessions)
export function useDeskSessions(id: number) {
  return useQuery({
    queryKey: ['desks', id, 'sessions'],
    enabled: Number.isInteger(id) && id > 0,
    queryFn: async () => {
      if (!USE_MOCK) return getJson<StudySession[]>(`/api/desks/${id}/sessions`)
      const desk = findMockDesk(id)
      return desk ? getMockSessions(desk) : []
    },
    refetchInterval: 10_000,
  })
}
