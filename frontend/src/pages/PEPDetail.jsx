import { useParams, Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { pepAPI } from '../services/api'
import '../App.css'

function PEPDetail() {
  const { id } = useParams()

  const { data: pep, isLoading, error } = useQuery({
    queryKey: ['pep', id],
    queryFn: () => pepAPI.getById(id).then(res => res.data),
  })

  const { data: relationships } = useQuery({
    queryKey: ['pep-relationships', id],
    queryFn: () => pepAPI.getRelationships(id).then(res => res.data),
    enabled: !!id,
  })

  if (isLoading) return <div className="card">Loading...</div>
  if (error) return <div className="card">Error: {error.message}</div>
  if (!pep) return <div className="card">PEP not found</div>

  return (
    <div>
      <Link to="/" className="btn btn-secondary" style={{ marginBottom: '1rem' }}>
        ← Back to List
      </Link>

      <div className="card">
        <h2>{pep.name}</h2>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '1rem', marginTop: '1rem' }}>
          <div>
            <strong>Position:</strong> {pep.custom_position || pep.position}
          </div>
          <div>
            <strong>Organization:</strong> {pep.organization}
          </div>
          <div>
            <strong>Risk Level:</strong>{' '}
            <span className={`badge badge-${pep.risk_level}`}>{pep.risk_level}</span>
          </div>
          <div>
            <strong>Status:</strong>{' '}
            <span className={`badge badge-${pep.status}`}>{pep.status}</span>
          </div>
          <div>
            <strong>PEP Type:</strong> {pep.pep_type}
          </div>
          <div>
            <strong>EDD Status:</strong> {pep.edd_status}
          </div>
          {pep.date_of_birth && (
            <div>
              <strong>Date of Birth:</strong> {new Date(pep.date_of_birth).toLocaleDateString()}
            </div>
          )}
          {pep.nationality && (
            <div>
              <strong>Nationality:</strong> {pep.nationality.name}
            </div>
          )}
        </div>

        {pep.notes && (
          <div style={{ marginTop: '1rem' }}>
            <strong>Notes:</strong>
            <p style={{ marginTop: '0.5rem', whiteSpace: 'pre-wrap' }}>{pep.notes}</p>
          </div>
        )}

        <div style={{ marginTop: '1rem', display: 'flex', gap: '1rem' }}>
          <button className="btn btn-primary" onClick={() => pepAPI.scheduleEDDReview(id)}>
            Schedule EDD Review
          </button>
          <button className="btn btn-primary" onClick={() => pepAPI.verifyXacxom(id)}>
            Verify with Xacxom
          </button>
        </div>
      </div>

      {relationships && relationships.length > 0 && (
        <div className="card" style={{ marginTop: '1rem' }}>
          <h3>Relationships</h3>
          <table className="table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Type</th>
                <th>Relation</th>
              </tr>
            </thead>
            <tbody>
              {relationships.map((rel) => (
                <tr key={rel.id}>
                  <td>{rel.name}</td>
                  <td>{rel.relationship_type}</td>
                  <td>{rel.family_relation || rel.association_type || '-'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

export default PEPDetail


