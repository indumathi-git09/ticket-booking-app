import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function BookingsPage() {
  const [bookings, setBookings] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    ticketService.getBookings()
      .then(setBookings)
      .catch(() => setError('Failed to load bookings.'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <div className="text-center py-8">Loading...</div>

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">My Bookings</h1>
      {error && <Alert message={error} />}

      {bookings.length === 0 ? (
        <div className="bg-yellow-50 border border-yellow-200 rounded p-4 text-center">
          You have no bookings yet.{' '}
          <Link to="/search" className="text-indigo-600 hover:underline">Search tickets</Link>
        </div>
      ) : (
        <div className="space-y-3">
          {bookings.map((b) => (
            <Link key={b.id} to={`/bookings/${b.id}`}
              className="block bg-white p-4 rounded-lg shadow hover:shadow-md transition">
              <div className="flex justify-between items-center">
                <div>
                  <div className="font-semibold">Booking #{b.id}</div>
                  <div className="text-sm text-gray-600">
                    {b.seats_booked} seat(s) | {new Date(b.booking_date).toLocaleDateString()}
                  </div>
                </div>
                <span className={`px-3 py-1 rounded text-sm font-medium ${
                  b.booking_status === 'Active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
                }`}>
                  {b.booking_status}
                </span>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
