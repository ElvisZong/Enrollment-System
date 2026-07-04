import { useEffect } from 'react'
import { api } from '../api/client'

export function useNotificationsSocket(enabled: boolean, onMessage: (data: unknown) => void) {
  useEffect(() => {
    if (!enabled) return
    const token = localStorage.getItem('course_planner_token')
    if (!token) return

    const wsUrl = api.baseUrl.replace(/^http/, 'ws') + `/ws/notifications?token=${encodeURIComponent(token)}`
    const socket = new WebSocket(wsUrl)

    socket.onmessage = (event) => {
      try {
        onMessage(JSON.parse(event.data))
      } catch {
        onMessage(event.data)
      }
    }

    return () => socket.close()
  }, [enabled, onMessage])
}
