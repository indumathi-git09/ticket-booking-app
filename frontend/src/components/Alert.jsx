export default function Alert({ message, type = 'error', onClose }) {
  const bgColor = type === 'error' ? 'bg-red-100 text-red-700' : 'bg-green-100 text-green-700'

  return (
    <div className={`${bgColor} px-4 py-3 rounded mb-4 flex justify-between items-center`}>
      <span>{message}</span>
      {onClose && (
        <button onClick={onClose} className="font-bold text-lg">&times;</button>
      )}
    </div>
  )
}
