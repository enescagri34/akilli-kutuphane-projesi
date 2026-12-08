import Typography from '@mui/material/Typography'
import Paper from '@mui/material/Paper'

export default function AdminPage() {
  return (
    <>
      <Typography variant="h4" gutterBottom>
        Yönetici Paneli
      </Typography>
      <Paper sx={{ p: 3 }}>
        <Typography color="text.secondary">
          Burada günlük kullanım istatistikleri, yoğun saatler ve grafikler gösterilecek.
        </Typography>
      </Paper>
    </>
  )
}
