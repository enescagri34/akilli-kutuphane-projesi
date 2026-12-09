import { useQuery } from '@tanstack/react-query'
import type { AdminAnalytics } from '../types/analytics'
import { getMockAnalytics } from '../mocks/analytics'

// Backend hazır olunca bunu false yapacağız
const USE_MOCK = true

export function useAdminAnalytics() {
  return useQuery({
    queryKey: ['analytics', 'admin'],
    queryFn: async (): Promise<AdminAnalytics> => {
      if (USE_MOCK) return getMockAnalytics()
      const res = await fetch('/api/analytics/usage')
      if (!res.ok) throw new Error('İstatistikler alınamadı')
      return res.json()
    },
    refetchInterval: 60_000, // dakikada bir yenile
  })
}
