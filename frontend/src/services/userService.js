import axios from 'axios'

const API_BASE = '/api/users'

export const userService = {
  async register(data) {
    const res = await axios.post(`${API_BASE}/register`, data)
    return res.data
  },

  async login(data) {
    const res = await axios.post(`${API_BASE}/login`, data)
    return res.data
  },

  async getProfile() {
    const res = await axios.get(`${API_BASE}/profile`)
    return res.data
  },

  async updateProfile(data) {
    const res = await axios.put(`${API_BASE}/profile`, data)
    return res.data
  },

  async changePassword(data) {
    const res = await axios.post(`${API_BASE}/change-password`, data)
    return res.data
  },
}
