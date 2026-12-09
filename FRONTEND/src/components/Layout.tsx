import { NavLink, Outlet } from 'react-router'
import AppBar from '@mui/material/AppBar'
import Toolbar from '@mui/material/Toolbar'
import Typography from '@mui/material/Typography'
import Button from '@mui/material/Button'
import Container from '@mui/material/Container'
import Box from '@mui/material/Box'
import LocalLibraryIcon from '@mui/icons-material/LocalLibrary'
import SchoolIcon from '@mui/icons-material/School'
import DashboardIcon from '@mui/icons-material/Dashboard'

const navButtonSx = {
  color: 'inherit',
  minWidth: 0,
  px: { xs: 1, sm: 2 },
  '& .MuiButton-startIcon': { mr: { xs: 0, sm: 1 } },
  '&.active': { bgcolor: 'rgba(255,255,255,0.18)' },
}

// Telefonda sadece ikon, geniş ekranda ikon + yazı
const hideOnPhone = { display: { xs: 'none', sm: 'inline' } }

export default function Layout() {
  return (
    <Box sx={{ minHeight: '100vh' }}>
      <AppBar position="sticky" elevation={0}>
        <Toolbar sx={{ gap: 1 }}>
          <LocalLibraryIcon />
          <Typography variant="h6" sx={{ flexGrow: 1, fontWeight: 700, fontSize: { xs: 17, sm: 20 } }}>
            Akıllı Kütüphane
          </Typography>
          <Button component={NavLink} to="/" end startIcon={<SchoolIcon />} sx={navButtonSx} aria-label="Öğrenci Paneli">
            <Box component="span" sx={hideOnPhone}>
              Öğrenci Paneli
            </Box>
          </Button>
          <Button component={NavLink} to="/yonetici" startIcon={<DashboardIcon />} sx={navButtonSx} aria-label="Yönetici Paneli">
            <Box component="span" sx={hideOnPhone}>
              Yönetici Paneli
            </Box>
          </Button>
        </Toolbar>
      </AppBar>
      <Container maxWidth="lg" sx={{ py: { xs: 2, sm: 4 } }}>
        <Outlet />
      </Container>
    </Box>
  )
}
