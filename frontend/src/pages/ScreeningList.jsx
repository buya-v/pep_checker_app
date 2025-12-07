import { useState } from 'react'
import { useQuery, useMutation } from '@tanstack/react-query'
import { screeningAPI } from '../services/api'
import '../App.css'

function ScreeningList() {
  const [formData, setFormData] = useState({
    name: '',
    date_of_birth: '',
    screening_type: 'initial',
  })

  const { data: screenings, isLoading, refetch } = useQuery({
    queryKey: ['screenings'],
    queryFn: () => screeningAPI.getAll().then(res => res.data),
  })

  const createMutation = useMutation({
    mutationFn: (data) => screeningAPI.create(data),
    onSuccess: () => {
      refetch()
      setFormData({ name: '', date_of_birth: '', screening_type: 'initial' })
    },
  })

  const screenMutation = useMutation({
    mutationFn: (id) => screeningAPI.screenName(id),
    onSuccess: () => refetch(),
  })

  const handleSubmit = (e) => {
    e.preventDefault()
    createMutation.mutate(formData)
  }

  if (isLoading) return <div className="card">Loading...</div>

  return (
    <div>
      <div className="card">
        <h2>PEP Screening</h2>
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Name to Screen</label>
            <input
              type="text"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label>Date of Birth</label>
            <input
              type="date"
              value={formData.date_of_birth}
              onChange={(e) => setFormData({ ...formData, date_of_birth: e.target.value })}
            />
          </div>
          <div className="form-group">
            <label>Screening Type</label>
            <select
              value={formData.screening_type}
              onChange={(e) => setFormData({ ...formData, screening_type: e.target.value })}
            >
              <option value="initial">Initial Screening</option>
              <option value="periodic">Periodic Review</option>
              <option value="trigger">Trigger Event</option>
              <option value="exit">Exit Screening</option>
            </select>
          </div>
          <button type="submit" className="btn btn-primary">
            Create Screening
          </button>
        </form>
      </div>

      <div className="card">
        <h3>Screening History</h3>
        <table className="table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Date</th>
              <th>Type</th>
              <th>Result</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {screenings && screenings.length > 0 ? (
              screenings.map((screening) => (
                <tr key={screening.id}>
                  <td>{screening.name}</td>
                  <td>{new Date(screening.screening_date).toLocaleString()}</td>
                  <td>{screening.screening_type}</td>
                  <td>
                    {screening.result ? (
                      <span className={`badge badge-${screening.result === 'match' ? 'high' : 'medium'}`}>
                        {screening.result}
                      </span>
                    ) : (
                      <button
                        className="btn btn-primary"
                        onClick={() => screenMutation.mutate(screening.id)}
                      >
                        Run Screening
                      </button>
                    )}
                  </td>
                  <td>
                    {screening.matched_pep && (
                      <a href={`/peps/${screening.matched_pep.id}`}>View PEP</a>
                    )}
                  </td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan="5" style={{ textAlign: 'center' }}>
                  No screenings found
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

export default ScreeningList


