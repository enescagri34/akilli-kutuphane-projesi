import { Routes, Route } from 'react-router'
import Layout from './components/Layout'
import StudentPage from './pages/StudentPage'
import AdminPage from './pages/AdminPage'
import DeskDetailPage from './pages/DeskDetailPage'

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<StudentPage />} />
        <Route path="yonetici" element={<AdminPage />} />
        <Route path="masa/:id" element={<DeskDetailPage />} />
      </Route>
    </Routes>
  )
}
