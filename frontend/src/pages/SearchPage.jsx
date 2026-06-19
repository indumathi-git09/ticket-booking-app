import { useState } from 'react'
import { Link } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function SearchPage() {
  const [filters, setFilters] = useState({ source: '', destination: '', travel_date: '', ticket_type: '' })
  const [results, setResults] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [searched, setSearched] = useState(false)

  const handleChange = (e) => {
    setFilters({ ...filters, [e.target.name]: e.target.value })
  }

  const handleSearch = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    setSearched(true)
    try {
      const params = {}
      Object.entries(filters).forEach(([key, val]) => {
        if (val) params[key] = val
      })
      const data = await ticketService.searchTickets(params)
      setResults(data)
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to search tickets.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">Search Tickets</h1>

      <form onSubmit={handleSearch} className="bg-white p-6 rounded-lg shadow mb-6">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Source</label>
            <input name="source" value={filters.source} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="New York" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Destination</label>
            <input name="destination" value={filters.destination} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="Boston" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Travel Date</label>
            <input name="travel_date" type="date" value={filters.travel_date} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Ticket Type</label>
            <select name="ticket_type" value={filters.ticket_type} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500">
              <option value="">All</option>
              <option value="Economy">Economy</option>
              <option value="Business">Business</option>
            </select>
          </div>
        </div>
        <button type="submit"
          className="bg-indigo-600 text-white px-6 py-2 rounded hover:bg-indigo-700 font-medium">
          {loading ? 'Searching...' : 'Search'}
        </button>
      </form>

      {error && <Alert message={error} />}

      {searched && results.length === 0 && (
        <div className="bg-yellow-50 border border-yellow-200 rounded p-4 text-center">
          No tickets found. Try adjusting your search criteria.
        </div>
      )}

      <div className="space-y-3">
        {results.map((ticket) => (
          <div key={ticket.id} className="bg-white p-4 rounded-lg shadow flex justify-between items-center">
            <div>
              <div className="font-semibold">{ticket.source} → {ticket.destination}</div>
              <div className="text-sm text-gray-600">
                {ticket.travel_date} | {ticket.ticket_type} | {ticket.available_seats} seats left
              </div>
            </div>
            <div className="flex items-center gap-4">
              <span className="text-lg font-bold text-indigo-600">${ticket.price.toFixed(2)}</span>
              <Link to={`/book/${ticket.id}`}
                className="bg-indigo-600 text-white px-4 py-2 rounded hover:bg-indigo-700 text-sm">
                Book
              </Link>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
