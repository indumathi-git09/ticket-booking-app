import { useState } from 'react'
import { Link } from 'react-router-dom'
import { userService } from '../services/userService'
import Alert from '../components/Alert'

export default function ChangePasswordPage() {
  const [form, setForm] = useState({ current_password: '', new_password: '', confirm_password: '' })
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')

    if (form.new_password !== form.confirm_password) {
      setError('New passwords do not match.')
      return
    }

    try {
      await userService.changePassword({
        current_password: form.current_password,
        new_password: form.new_password,
      })
      setSuccess('Password changed successfully.')
      setForm({ current_password: '', new_password: '', confirm_password: '' })
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to change password.')
    }
  }

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <Link to="/profile" className="text-indigo-600 hover:underline mb-4 inline-block">&larr; Back to Profile</Link>
      <h1 className="text-2xl font-bold mb-6">Change Password</h1>

      <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow space-y-4">
        {error && <Alert message={error} />}
        {success && <Alert message={success} type="success" />}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Current Password</label>
          <input name="current_password" type="password" value={form.current_password} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">New Password (min 8 chars)</label>
          <input name="new_password" type="password" value={form.new_password} onChange={handleChange} required minLength={8}
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Confirm New Password</label>
          <input name="confirm_password" type="password" value={form.confirm_password} onChange={handleChange} required minLength={8}
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <button type="submit"
          className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
          Change Password
        </button>
      </form>
    </div>
  )
}
