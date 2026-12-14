import { Link } from 'react-router'
import Box from '@mui/material/Box'
import Paper from '@mui/material/Paper'
import Typography from '@mui/material/Typography'
import Chip from '@mui/material/Chip'
import Button from '@mui/material/Button'
import Alert from '@mui/material/Alert'
import StarIcon from '@mui/icons-material/Star'
import type { Desk } from '../types/desk'
import { rankDesks } from '../utils/recommend'

export default function RecommendedDesks({ desks }: { desks: Desk[] }) {
  const top = rankDesks(desks).slice(0, 3)

  if (top.length === 0) {
    return <Alert severity="info">Ölçümü tamamlanmış boş masa henüz yok. Boş masaları haritadan inceleyebilirsin.</Alert>
  }

  return (
    <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: 'repeat(3, 1fr)' } }}>
      {top.map((item, i) => (
        <Paper
          key={item.desk.id}
          sx={{
            p: 2.5,
            border: 2,
            borderColor: i === 0 ? 'success.main' : 'transparent',
            display: 'flex',
            flexDirection: 'column',
            gap: 1,
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
            <Typography variant="h5" sx={{ fontWeight: 700 }}>
              Masa {item.desk.desk_number}
            </Typography>
            {i === 0 && <Chip icon={<StarIcon />} label="En iyi seçim" color="success" size="small" />}
          </Box>
          <Typography>
            Çalışma Puanı: <b>{item.score}/100</b>
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Sıcaklık {item.desk.temperature} °C · Nem %{item.desk.humidity}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {item.desk.zone} Bölgesi doluluğu: %{item.zoneRate}
          </Typography>
          <Button component={Link} to={`/masa/${item.desk.id}`} variant="outlined" size="small" sx={{ mt: 'auto', alignSelf: 'flex-start' }}>
            Detayı gör
          </Button>
        </Paper>
      ))}
    </Box>
  )
}
