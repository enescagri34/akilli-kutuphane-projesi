import Typography from '@mui/material/Typography'
import Paper from '@mui/material/Paper'
import Box from '@mui/material/Box'
import Alert from '@mui/material/Alert'
import CircularProgress from '@mui/material/CircularProgress'
import LinearProgress from '@mui/material/LinearProgress'
import { useDesks } from '../api/desks'
import DeskMap from '../components/DeskMap'
import StatCard from '../components/StatCard'
import RecommendedDesks from '../components/RecommendedDesks'
import { countDesks } from '../utils/deskAvailability'

export default function StudentPage() {
  const { data: desks, isLoading, isError } = useDesks()

  if (isLoading) return <CircularProgress />
  if (isError || !desks) return <Alert severity="error">Masa bilgileri alınamadı.</Alert>

  const counts = countDesks(desks)
  const zones = [...new Set(desks.map((d) => d.zone))]

  return (
    <>
      <Typography variant="h4" gutterBottom>
        Öğrenci Paneli
      </Typography>

      <Box
        sx={{
          display: 'grid',
          gap: 2,
          gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(3, 1fr)' },
          mb: 3,
        }}
      >
        <StatCard label="Toplam masa" value={counts.total} />
        <StatCard label="Boş masa" value={counts.empty} color="success.main" />
        <StatCard label="Dolu masa" value={counts.occupied} color="error.main" />
        <StatCard label="Onay bekleyen" value={counts.pending} color="warning.main" />
        <StatCard label="Kısa süreli ayrılan" value={counts.grace} color="warning.main" />
        <StatCard label="Veri alınamayan" value={counts.offline} color="text.secondary" />
        <StatCard label="Kullanılamayan (%)" value={`%${counts.unavailableRate}`} />
      </Box>

      {counts.offline > 0 && <Alert severity="warning" sx={{ mb: 2 }}>
        {counts.offline} masadan güncel sensör verisi alınmıyor; güvenlik için boş olarak gösterilmiyor.
      </Alert>}

      <Typography variant="h6" sx={{ mb: 2 }}>
        Senin için önerilen masalar
      </Typography>
      <Box sx={{ mb: 4 }}>
        <RecommendedDesks desks={desks} />
      </Box>

      <Paper sx={{ p: 3 }}>
        <Typography variant="h6" gutterBottom>
          Bölgelere göre doluluk
        </Typography>
        {zones.map((zone) => {
          const zoneDesks = desks.filter((d) => d.zone === zone)
          const zoneCounts = countDesks(zoneDesks)
          const zoneBusy = zoneCounts.unavailable
          const zoneRate = zoneCounts.unavailableRate
          return (
            <Box key={zone} sx={{ mb: 2 }}>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 0.5 }}>
                <Typography>{zone} Bölgesi</Typography>
                <Typography color="text.secondary">
                  %{zoneRate} ({zoneDesks.length - zoneBusy} boş)
                </Typography>
              </Box>
              <LinearProgress
                variant="determinate"
                value={zoneRate}
                color={zoneRate > 80 ? 'error' : zoneRate > 50 ? 'warning' : 'success'}
                sx={{ height: 10, borderRadius: 5 }}
              />
            </Box>
          )
        })}
      </Paper>

      <Typography variant="h6" sx={{ mt: 4, mb: 2 }}>
        Kütüphane haritası
      </Typography>
      <DeskMap desks={desks} />
    </>
  )
}
