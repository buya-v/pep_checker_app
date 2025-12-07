import { useState, useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { pepAPI } from '../services/api'
import '../App.css'

function PEPList() {
  const [filters, setFilters] = useState({
    name: '',
    risk_level: '',
    status: '',
    active: true,
  })

  const { data: peps, isLoading, error, refetch } = useQuery({
    queryKey: ['peps', filters],
    queryFn: () => pepAPI.getAll(filters).then(res => res.data),
  })

  const handleFilterChange = (field, value) => {
    setFilters(prev => ({ ...prev, [field]: value }))
  }

  if (isLoading) return <div className="card">Loading...</div>
  if (error) return <div className="card">Error: {error.message}</div>

  return (
    <div>
      <div className="card">
        <h2>PEP Persons</h2>
        <div style={{ display: 'flex', gap: '1rem', marginTop: '1rem', flexWrap: 'wrap' }}>
          <div className="form-group" style={{ flex: '1', minWidth: '200px' }}>
            <label>Name</label>
            <input
              type="text"
              value={filters.name}
              onChange={(e) => handleFilterChange('name', e.target.value)}
              placeholder="Search by name..."
            />
          </div>
          <div className="form-group" style={{ flex: '1', minWidth: '150px' }}>
            <label>Risk Level</label>
            <select
              value={filters.risk_level}
              onChange={(e) => handleFilterChange('risk_level', e.target.value)}
            >
              <option value="">All</option>
              <option value="high">High</option>
              <option value="medium">Medium</option>
              <option value="low">Low</option>
            </select>
          </div>
          <div className="form-group" style={{ flex: '1', minWidth: '150px' }}>
            <label>Status</label>
            <select
              value={filters.status}
              onChange={(e) => handleFilterChange('status', e.target.value)}
            >
              <option value="">All</option>
              <option value="active">Active</option>
              <option value="former">Former</option>
              <option value="deceased">Deceased</option>
            </select>
          </div>
        </div>
        <button className="btn btn-primary" style={{ marginTop: '1rem' }}>
          Add New PEP
        </button>
      </div>

      <div className="card">
        <table className="table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Position</th>
              <th>Organization</th>
              <th>Risk Level</th>
              <th>Status</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {peps && peps.length > 0 ? (
              peps.map((pep) => (
                <tr key={pep.id}>
                  <td>{pep.name}</td>
                  <td>{pep.custom_position || pep.position}</td>
                  <td>{pep.organization}</td>
                  <td>
                    <span className={`badge badge-${pep.risk_level}`}>
                      {pep.risk_level}
                    </span>
                  </td>
                  <td>
                    <span className={`badge badge-${pep.status}`}>
                      {pep.status}
                    </span>
                  </td>
                  <td>
                    <Link to={`/peps/${pep.id}`} className="btn btn-secondary">
                      View
                    </Link>
                  </td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan="6" style={{ textAlign: 'center' }}>
                  No PEPs found
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

export default PEPList


