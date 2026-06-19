import { useState, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function BookingPage() {
  const { ticketId } = useParams()
  const navigate = useNavigate()
  const [ticket, setTicket] = useState(null)
  const [seats, setSeats] = useState(1)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    ticketService.getTicketById(ticketId)
      .then(setTicket)
      .catch(() => setError('Failed to load ticket details.'))
      .finally(() => setLoading(false))
  }, [ticketId])

  const handleBook = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')
    try {
      const booking = await ticketService.createBooking({ ticket_id: ticketId, seats_booked: seats })
      setSuccess(`Booking confirmed! Booking ID: ${booking.id}`)
      setTimeout(() => navigate('/bookings'), 2000)
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create booking.')
    }
  }

  if (loading) return <div className="text-center py-8">Loading...</div>
  if (!ticket) return <div className="text-center py-8">Ticket not found.</div>

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">Book Ticket</h1>
      {error && <Alert message={error} />}
      {success && <Alert message={success} type="success" />}

      <div className="bg-white p-6 rounded-lg shadow mb-6">
        <div className="text-lg font-semibold">{ticket.source} → {ticket.destination}</div>
        <div className="text-sm text-gray-600">{ticket.travel_date} | {ticket.ticket_type}</div>
        <div className="text-2xl font-bold text-indigo-600 mt-2">${ticket.price.toFixed(2)} per seat</div>
        <div className="text-sm text-gray-500">{ticket.available_seats} seats available</div>
      </div>

      <form onSubmit={handleBook} className="bg-white p-6 rounded-lg shadow">
        <div className="mb-4">
          <label className="block text-sm font-medium text-gray-700 mb-1">Number of Seats</label>
          <input type="number" min="1" max={ticket.available_seats} value={seats}
            onChange={(e) => setSeats(parseInt(e.target.value) || 1)}
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div className="text-lg font-semibold mb-4">
          Total: ${(ticket.price * seats).toFixed(2)}
        </div>
        <button type="submit"
          className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
          Confirm Booking
        </button>
      </form>
    </div>
  )
}
