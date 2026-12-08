import Typography from '@mui/material/Typography'
import Paper from '@mui/material/Paper'

export default function StudentPage() {
  return (
    <>
      <Typography variant="h4" gutterBottom>
        Öğrenci Paneli
      </Typography>
      <Paper sx={{ p: 3 }}>
        <Typography color="text.secondary">
          Burada boş masalar, kütüphane doluluk oranı ve önerilen masa gösterilecek.
        </Typography>
      </Paper>
    </>
  )
}
