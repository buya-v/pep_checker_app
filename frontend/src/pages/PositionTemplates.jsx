import { useState } from 'react'
import { useQuery, useMutation } from '@tanstack/react-query'
import { positionTemplateAPI } from '../services/api'
import '../App.css'

function PositionTemplates() {
  const [filters, setFilters] = useState({
    country_id: '',
    category: '',
  })

  const { data: templates, isLoading, refetch } = useQuery({
    queryKey: ['position-templates', filters],
    queryFn: () => positionTemplateAPI.getAll(filters).then(res => res.data),
  })

  if (isLoading) return <div className="card">Loading...</div>

  return (
    <div>
      <div className="card">
        <h2>PEP Position Templates</h2>
        <div style={{ display: 'flex', gap: '1rem', marginTop: '1rem' }}>
          <div className="form-group" style={{ flex: '1' }}>
            <label>Category</label>
            <select
              value={filters.category}
              onChange={(e) => setFilters({ ...filters, category: e.target.value })}
            >
              <option value="">All Categories</option>
              <option value="head_state">Head of State/Government</option>
              <option value="parliament">Member of Parliament</option>
              <option value="governor">Governor</option>
              <option value="judicial">Judicial</option>
              <option value="central_bank_board">Central Bank Board</option>
              <option value="diplomat_military">Diplomat/Military</option>
              <option value="state_enterprise">State Enterprise</option>
              <option value="party_official">Party Official</option>
              <option value="intl_director">International Director</option>
              <option value="intl_board">International Board</option>
              <option value="intl_senior">International Senior</option>
              <option value="other">Other</option>
            </select>
          </div>
        </div>
      </div>

      <div className="card">
        <table className="table">
          <thead>
            <tr>
              <th>Position Title</th>
              <th>Category</th>
              <th>Country</th>
              <th>Year</th>
              <th>Notes</th>
            </tr>
          </thead>
          <tbody>
            {templates && templates.length > 0 ? (
              templates.map((template) => (
                <tr key={template.id}>
                  <td>{template.name}</td>
                  <td>{template.category}</td>
                  <td>{template.country ? template.country.name : '-'}</td>
                  <td>{template.year || '-'}</td>
                  <td>{template.notes || '-'}</td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan="5" style={{ textAlign: 'center' }}>
                  No position templates found
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

export default PositionTemplates


