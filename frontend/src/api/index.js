import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 120000
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const message = error.response?.data?.error || error.message || '请求失败'
    return Promise.reject(new Error(message))
  }
)

export const meetingApi = {
  list(params) {
    return api.get('/meetings', { params })
  },
  get(id) {
    return api.get(`/meetings/${id}`)
  },
  getStatus(id) {
    return api.get(`/meetings/${id}/status`)
  },
  create(formData) {
    return api.post('/meetings', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
  },
  delete(id) {
    return api.delete(`/meetings/${id}`)
  },
  updateMinutes(id, data) {
    return api.put(`/meetings/${id}/minutes`, data)
  },
  reprocess(id) {
    return api.post(`/meetings/${id}/reprocess`)
  }
}

export const actionItemApi = {
  list(params) {
    return api.get('/action-items', { params })
  },
  update(id, data) {
    return api.put(`/action-items/${id}`, data)
  }
}

export default api
