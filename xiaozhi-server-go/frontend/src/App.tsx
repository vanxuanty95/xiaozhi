import { BrowserRouter, Routes, Route } from 'react-router-dom'
import AppLayout from './components/Layout'
import Dashboard from './pages/Dashboard'
import Agents from './pages/Agents'
import Devices from './pages/Devices'
import Users from './pages/Users'
import Settings from './pages/Settings'
import Providers from './pages/Providers'
import Login from './pages/Login'
import Register from './pages/Register'

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="/*" element={
          <AppLayout>
            <Routes>
              <Route path="/" element={<Dashboard />} />
              <Route path="/agents" element={<Agents />} />
              <Route path="/devices" element={<Devices />} />
              <Route path="/providers" element={<Providers />} />
              <Route path="/users" element={<Users />} />
              <Route path="/settings" element={<Settings />} />
            </Routes>
          </AppLayout>
        } />
      </Routes>
    </BrowserRouter>
  )
}

export default App

