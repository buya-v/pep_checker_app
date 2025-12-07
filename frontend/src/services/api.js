import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
})

export const pepAPI = {
  getAll: (filters = {}) => api.get('/peps', { params: filters }),
  getById: (id) => api.get(`/peps/${id}`),
  create: (data) => api.post('/peps', data),
  update: (id, data) => api.put(`/peps/${id}`, data),
  delete: (id) => api.delete(`/peps/${id}`),
  getRelationships: (id) => api.get(`/peps/${id}/relationships`),
  scheduleEDDReview: (id) => api.post(`/peps/${id}/edd-review`),
  requestApproval: (id, userId) => api.post(`/peps/${id}/approval`, { user_id: userId }),
  verifyXacxom: (id) => api.post(`/peps/${id}/verify-xacxom`),
}

export const screeningAPI = {
  getAll: (filters = {}) => api.get('/screenings', { params: filters }),
  getById: (id) => api.get(`/screenings/${id}`),
  create: (data) => api.post('/screenings', data),
  screenName: (id) => api.post(`/screenings/${id}/screen`),
}

export const aiAPI = {
  searchPEPs: (data) => api.post('/ai/search-peps', data),
  searchPositions: (data) => api.post('/ai/search-positions', data),
}

export const positionTemplateAPI = {
  getAll: (filters = {}) => api.get('/position-templates', { params: filters }),
  getById: (id) => api.get(`/position-templates/${id}`),
  create: (data) => api.post('/position-templates', data),
  update: (id, data) => api.put(`/position-templates/${id}`, data),
  delete: (id) => api.delete(`/position-templates/${id}`),
}

export const countryAPI = {
  getAll: () => api.get('/countries'),
}

export default api


