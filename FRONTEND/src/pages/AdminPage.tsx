import Typography from '@mui/material/Typography'
import Paper from '@mui/material/Paper'
import Box from '@mui/material/Box'
import Alert from '@mui/material/Alert'
import CircularProgress from '@mui/material/CircularProgress'
import { LineChart } from '@mui/x-charts/LineChart'
import { BarChart } from '@mui/x-charts/BarChart'
import StatCard from '../components/StatCard'
import { useAdminAnalytics } from '../api/analytics'
import { useDesks } from '../api/desks'
import { countDesks } from '../utils/deskAvailability'

function formatDuration(minutes: number) {
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return h > 0 ? `${h} sa ${m} dk` : `${m} dk`
}

export default function AdminPage() {
  const { data, isLoading, isError } = useAdminAnalytics()
  const { data: desks } = useDesks()

  if (isLoading) return <CircularProgress />
  if (isError || !data) return <Alert severity="error">İstatistikler alınamadı.</Alert>

  const { summary, hourly, zones, weekly } = data
  const counts = countDesks(desks ?? [])

  return (
    <>
      <Typography variant="h4" gutterBottom>
        Yönetici Paneli
      </Typography>

      <Box
        sx={{
          display: 'grid',
          gap: 2,
          gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(3, 1fr)' },
          mb: 3,
        }}
      >
        <StatCard label="Şu an kullanılamayan" value={`%${counts.unavailableRate}`}
          hint={`${counts.unavailable} / ${counts.total} masa · ${counts.occupied} dolu, ${counts.pending} onay bekliyor, ${counts.grace} ayrıldı, ${counts.offline} çevrimdışı`} />
        <StatCard label="Bugünkü toplam kullanım" value={`${summary.total_usage_hours} saat`} />
        <StatCard label="En yoğun saat" value={summary.peak_hour} />
        <StatCard label="Ortalama oturum" value={formatDuration(summary.avg_session_minutes)} />
        <StatCard label="En yoğun bölge" value={summary.busiest_zone === '—' ? '—' : `${summary.busiest_zone} Bölgesi`} color="error.main" />
        <StatCard label="En az kullanılan bölge" value={summary.least_busy_zone === '—' ? '—' : `${summary.least_busy_zone} Bölgesi`} color="success.main" />
      </Box>

      <Alert severity="info" sx={{ mb: 2 }}>
        Bu grafikler sensörlerden otomatik türetilen oturumları içerir: {desks?.filter(d => !d.is_simulated).length ?? 0} gerçek,
        {' '}{desks?.filter(d => d.is_simulated).length ?? 0} simüle masa.
        Simülasyon kaynaklı kullanım verileri gerçek öğrenci istatistiği değildir.
      </Alert>

      <Paper sx={{ p: 3, mb: 3 }}>
        <Typography variant="h6">Saatlik doluluk (bugün)</Typography>
        <LineChart
          height={300}
          xAxis={[{ scaleType: 'point', data: hourly.map((h) => h.hour) }]}
          yAxis={[{ min: 0, max: 100 }]}
          series={[
            {
              data: hourly.map((h) => h.occupancy),
              label: 'Doluluk (%)',
              area: true,
              showMark: false,
              color: '#1565c0',
            },
          ]}
        />
      </Paper>

      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' } }}>
        <Paper sx={{ p: 3 }}>
          <Typography variant="h6">Bölgelere göre kullanım (saat)</Typography>
          <BarChart
            height={280}
            xAxis={[{ scaleType: 'band', data: zones.map((z) => `${z.zone} Bölgesi`) }]}
            series={[{ data: zones.map((z) => z.hours), label: 'Kullanım (saat)', color: '#2e7d32' }]}
          />
        </Paper>
        <Paper sx={{ p: 3 }}>
          <Typography variant="h6">Bu hafta (günlük toplam saat)</Typography>
          <BarChart
            height={280}
            xAxis={[{ scaleType: 'band', data: weekly.map((d) => d.day) }]}
            series={[{ data: weekly.map((d) => d.hours), label: 'Kullanım (saat)', color: '#f9a825' }]}
          />
        </Paper>
      </Box>
    </>
  )
}
