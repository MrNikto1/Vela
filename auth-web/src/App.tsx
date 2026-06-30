import { BrowserRouter } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { ApiLogProvider } from './context/ApiLogContext'
import { AppRoutes } from './AppRoutes'
import { ApiLogConnector } from './components/ApiLogConnector'

function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <ApiLogProvider>
          <ApiLogConnector />
          <AppRoutes />
        </ApiLogProvider>
      </AuthProvider>
    </BrowserRouter>
  )
}

export default App
