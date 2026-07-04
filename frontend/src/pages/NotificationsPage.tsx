import { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import type { NotificationItem } from '../types'
import { useNotificationsSocket } from '../hooks/useNotificationsSocket'

export function NotificationsPage() {
  const [items, setItems] = useState<NotificationItem[]>([])
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api.get<NotificationItem[]>('/api/notifications/me').then(setItems).catch((err) => setError(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  useNotificationsSocket(true, () => {
    setMessage('A new notification arrived.')
    load()
  })

  const markRead = async (notificationId: number) => {
    try {
      await api.put(`/api/notifications/${notificationId}/read`)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update notification')
    }
  }

  return (
    <section className="card">
      <h2>Notifications</h2>
      {message && <p className="success">{message}</p>}
      {error && <p className="error">{error}</p>}
      <ul className="list stacked">
        {items.map((item) => (
          <li key={item.id} className={item.isRead ? 'read' : 'unread'}>
            <div>
              <strong>{item.notification.title}</strong>
              <p>{item.notification.message}</p>
            </div>
            {!item.isRead && <button onClick={() => markRead(item.notificationId)}>Mark as read</button>}
          </li>
        ))}
      </ul>
    </section>
  )
}
