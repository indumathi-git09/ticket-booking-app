import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { userService } from '../services/userService'
import Alert from '../components/Alert'

export default function ProfilePage() {
  const { user, setUser } = useAuth()
  const [form, setForm] = useState({
    first_name: user?.first_name || '',
    last_name: user?.last_name || '',
    phone: user?.phone || '',
  })
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')
    try {
      const updated = await userService.updateProfile(form)
      setUser(updated)
      setSuccess('Profile updated successfully.')
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to update profile.')
    }
  }

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">My Profile</h1>
      {error && <Alert message={error} />}
      {success && <Alert message={success} type="success" />}

      <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow space-y-4">
        <div className="flex justify-between items-center pb-4 border-b">
          <span className="text-gray-600">Email</span>
          <span className="font-medium">{user?.email}</span>
        </div>
        <div className="flex justify-between items-center pb-4 border-b">
          <span className="text-gray-600">User ID</span>
          <span className="font-mono text-sm text-gray-500">{user?.id}</span>
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">First Name</label>
          <input name="first_name" value={form.first_name} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Last Name</label>
          <input name="last_name" value={form.last_name} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Phone</label>
          <input name="phone" value={form.phone} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <button type="submit"
          className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
          Save Changes
        </button>
      </form>

      <div className="mt-4 text-center">
        <Link to="/profile/password" className="text-indigo-600 hover:underline text-sm">
          Change Password
        </Link>
      </div>
    </div>
  )
}
