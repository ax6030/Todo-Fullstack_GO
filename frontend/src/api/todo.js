import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  headers: { 'Content-Type': 'application/json' },
})

export const todoApi = {
  getAll: (status) => api.get('/todos', { params: status ? { status } : {} }),
  getById: (id) => api.get(`/todos/${id}`),
  create: (title) => api.post('/todos', { title }),
  update: (id, payload) => api.put(`/todos/${id}`, payload),
  delete: (id) => api.delete(`/todos/${id}`),
}
