import { Routes, Route, Link } from 'react-router-dom'
import PEPList from './pages/PEPList'
import PEPDetail from './pages/PEPDetail'
import ScreeningList from './pages/ScreeningList'
import AISearch from './pages/AISearch'
import PositionTemplates from './pages/PositionTemplates'
import './App.css'

function App() {
  return (
    <div className="app">
      <nav className="navbar">
        <div className="nav-container">
          <h1 className="nav-title">PEP Checker</h1>
          <div className="nav-links">
            <Link to="/">PEPs</Link>
            <Link to="/screenings">Screenings</Link>
            <Link to="/ai-search">AI Search</Link>
            <Link to="/position-templates">Position Templates</Link>
          </div>
        </div>
      </nav>

      <main className="main-content">
        <Routes>
          <Route path="/" element={<PEPList />} />
          <Route path="/peps/:id" element={<PEPDetail />} />
          <Route path="/screenings" element={<ScreeningList />} />
          <Route path="/ai-search" element={<AISearch />} />
          <Route path="/position-templates" element={<PositionTemplates />} />
        </Routes>
      </main>
    </div>
  )
}

export default App


