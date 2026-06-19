import axios from 'axios'

const TICKET_API = '/api/tickets'
const BOOKING_API = '/api/bookings'

export const ticketService = {
  async searchTickets(params) {
    const res = await axios.get(`${TICKET_API}/search`, { params })
    return res.data
  },

  async getTicketById(id) {
    const res = await axios.get(`${TICKET_API}/${id}`)
    return res.data
  },

  async createBooking(data) {
    const res = await axios.post(BOOKING_API, data)
    return res.data
  },

  async getBookings() {
    const res = await axios.get(BOOKING_API)
    return res.data
  },

  async getBookingById(id) {
    const res = await axios.get(`${BOOKING_API}/${id}`)
    return res.data
  },

  async cancelBooking(id) {
    const res = await axios.put(`${BOOKING_API}/${id}/cancel`)
    return res.data
  },
}
