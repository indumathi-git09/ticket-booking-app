import { useState, useEffect } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function BookingDetailPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [booking, setBooking] = useState(null)
  const [error, setError] = useState('')
  const [cancelError, setCancelError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    ticketService.getBookingById(id)
      .then(setBooking)
      .catch((err) => {
        setError(err.response?.data?.error || 'Failed to load booking.')
      })
      .finally(() => setLoading(false))
  }, [id])

  const handleCancel = async () => {
    if (!window.confirm('Are you sure you want to cancel this booking?')) return
    setCancelError('')
    try {
      await ticketService.cancelBooking(id)
      navigate('/bookings')
    } catch (err) {
      setCancelError(err.response?.data?.error || 'Failed to cancel booking.')
    }
  }

  if (loading) return <div className="text-center py-8">Loading...</div>
  if (error) return <div className="max-w-4xl mx-auto px-4 py-8"><Alert message={error} /></div>
  if (!booking) return null

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <Link to="/bookings" className="text-indigo-600 hover:underline mb-4 inline-block">&larr; Back to Bookings</Link>
      <h1 className="text-2xl font-bold mb-6">Booking #{booking.id}</h1>

      {cancelError && <Alert message={cancelError} />}

      <div className="bg-white p-6 rounded-lg shadow space-y-3">
        <div className="flex justify-between">
          <span className="text-gray-600">Status</span>
          <span className={`px-3 py-1 rounded text-sm font-medium ${
            booking.booking_status === 'Active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
          }`}>
            {booking.booking_status}
          </span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Ticket ID</span>
          <span className="font-medium">{booking.ticket_id}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Seats Booked</span>
          <span className="font-medium">{booking.seats_booked}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Booking Date</span>
          <span className="font-medium">{new Date(booking.booking_date).toLocaleString()}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Total Price</span>
          <span className="font-bold text-lg">${booking.total_price.toFixed(2)}</span>
        </div>
      </div>

      {booking.booking_status === 'Active' && (
        <button onClick={handleCancel}
          className="w-full mt-6 bg-red-600 text-white py-2 rounded hover:bg-red-700 font-medium">
          Cancel Booking
        </button>
      )}
    </div>
  )
}
