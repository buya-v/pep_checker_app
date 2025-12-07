import { useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { aiAPI, countryAPI } from '../services/api'
import '../App.css'

function AISearch() {
  const [searchType, setSearchType] = useState('peps')
  const [pepSearchData, setPepSearchData] = useState({
    country_id: '',
    country_name: '',
    position: '',
    year: new Date().getFullYear().toString(),
    provider: 'gemini',
    model: 'gemini-2.5-flash',
  })
  const [positionSearchData, setPositionSearchData] = useState({
    country_id: '',
    country_name: '',
    year: new Date().getFullYear().toString(),
    provider: 'gemini',
    model: 'gemini-2.5-flash',
  })
  const [results, setResults] = useState(null)

  const { data: countries } = useQuery({
    queryKey: ['countries'],
    queryFn: () => countryAPI.getAll().then(res => res.data),
  })

  const pepSearchMutation = useMutation({
    mutationFn: (data) => aiAPI.searchPEPs(data),
    onSuccess: (res) => setResults(res.data),
    onError: (error) => {
      console.error('PEP search error:', error)
      alert(error.response?.data?.error || error.message || 'Failed to search PEPs')
    },
  })

  const positionSearchMutation = useMutation({
    mutationFn: (data) => aiAPI.searchPositions(data),
    onSuccess: (res) => setResults(res.data),
    onError: (error) => {
      console.error('Position search error:', error)
      alert(error.response?.data?.error || error.message || 'Failed to search positions')
    },
  })

  const handlePepSearch = (e) => {
    e.preventDefault()
    pepSearchMutation.mutate(pepSearchData)
  }

  const handlePositionSearch = (e) => {
    e.preventDefault()
    positionSearchMutation.mutate(positionSearchData)
  }

  return (
    <div>
      <div className="card">
        <h2>AI-Powered PEP Search</h2>
        <div style={{ marginBottom: '1rem' }}>
          <button
            className={`btn ${searchType === 'peps' ? 'btn-primary' : 'btn-secondary'}`}
            onClick={() => setSearchType('peps')}
            style={{ marginRight: '1rem' }}
          >
            Search PEPs
          </button>
          <button
            className={`btn ${searchType === 'positions' ? 'btn-primary' : 'btn-secondary'}`}
            onClick={() => setSearchType('positions')}
          >
            Search Positions
          </button>
        </div>

        {searchType === 'peps' ? (
          <form onSubmit={handlePepSearch}>
            <div className="form-group">
              <label>Country</label>
              <input
                type="text"
                value={pepSearchData.country_name}
                onChange={(e) => setPepSearchData({ ...pepSearchData, country_name: e.target.value })}
                placeholder="e.g., Mongolia"
                required
              />
            </div>
            <div className="form-group">
              <label>Position/Role</label>
              <input
                type="text"
                value={pepSearchData.position}
                onChange={(e) => setPepSearchData({ ...pepSearchData, position: e.target.value })}
                placeholder="e.g., Minister of Finance"
                required
              />
            </div>
            <div className="form-group">
              <label>Year/Period</label>
              <input
                type="text"
                value={pepSearchData.year}
                onChange={(e) => setPepSearchData({ ...pepSearchData, year: e.target.value })}
                placeholder="e.g., 2024 or 2020-2024"
                required
              />
            </div>
            <div className="form-group">
              <label>AI Provider</label>
              <select
                value={pepSearchData.provider}
                onChange={(e) => setPepSearchData({ ...pepSearchData, provider: e.target.value })}
              >
                <option value="gemini">Google Gemini</option>
                <option value="openai">OpenAI ChatGPT</option>
              </select>
            </div>
            <button type="submit" className="btn btn-primary" disabled={pepSearchMutation.isPending}>
              {pepSearchMutation.isPending ? 'Searching...' : 'Search PEPs'}
            </button>
          </form>
        ) : (
          <form onSubmit={handlePositionSearch}>
            <div className="form-group">
              <label>Country</label>
              <input
                type="text"
                value={positionSearchData.country_name}
                onChange={(e) => setPositionSearchData({ ...positionSearchData, country_name: e.target.value })}
                placeholder="e.g., Mongolia"
                required
              />
            </div>
            <div className="form-group">
              <label>Year</label>
              <input
                type="text"
                value={positionSearchData.year}
                onChange={(e) => setPositionSearchData({ ...positionSearchData, year: e.target.value })}
                placeholder="e.g., 2024"
                required
              />
            </div>
            <div className="form-group">
              <label>AI Provider</label>
              <select
                value={positionSearchData.provider}
                onChange={(e) => setPositionSearchData({ ...positionSearchData, provider: e.target.value })}
              >
                <option value="gemini">Google Gemini</option>
                <option value="openai">OpenAI ChatGPT</option>
              </select>
            </div>
            <button type="submit" className="btn btn-primary" disabled={positionSearchMutation.isPending}>
              {positionSearchMutation.isPending ? 'Searching...' : 'Search Positions'}
            </button>
          </form>
        )}
      </div>

      {results && (
        <div className="card">
          <h3>Results</h3>
          {searchType === 'peps' && results.peps && (
            <table className="table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Title</th>
                  <th>Start Year</th>
                  <th>End Year</th>
                  <th>Notes</th>
                </tr>
              </thead>
              <tbody>
                {results.peps.map((pep, idx) => (
                  <tr key={idx}>
                    <td>{pep.name}</td>
                    <td>{pep.specific_title}</td>
                    <td>{pep.start_year || '-'}</td>
                    <td>{pep.end_year || '-'}</td>
                    <td>{pep.notes}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {searchType === 'positions' && results.positions && (
            <table className="table">
              <thead>
                <tr>
                  <th>Position Title</th>
                  <th>Category</th>
                  <th>Notes</th>
                </tr>
              </thead>
              <tbody>
                {results.positions.map((pos, idx) => (
                  <tr key={idx}>
                    <td>{pos.position_title}</td>
                    <td>{pos.category}</td>
                    <td>{pos.notes}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}
    </div>
  )
}

export default AISearch

