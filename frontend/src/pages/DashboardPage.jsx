import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function DashboardPage() {
  const { user } = useAuth()

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-2">Welcome, {user?.first_name}!</h1>
      <p className="text-gray-600 mb-8">What would you like to do today?</p>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <Link to="/search" className="block bg-white p-6 rounded-lg shadow hover:shadow-md transition">
          <h2 className="text-lg font-semibold text-indigo-600 mb-2">Search Tickets</h2>
          <p className="text-gray-600 text-sm">Find available tickets by route, date, or type.</p>
        </Link>

        <Link to="/bookings" className="block bg-white p-6 rounded-lg shadow hover:shadow-md transition">
          <h2 className="text-lg font-semibold text-indigo-600 mb-2">My Bookings</h2>
          <p className="text-gray-600 text-sm">View your booking history and manage reservations.</p>
        </Link>

        <Link to="/profile" className="block bg-white p-6 rounded-lg shadow hover:shadow-md transition">
          <h2 className="text-lg font-semibold text-indigo-600 mb-2">My Profile</h2>
          <p className="text-gray-600 text-sm">Update your personal information and password.</p>
        </Link>
      </div>
    </div>
  )
}
