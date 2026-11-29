import { useEffect, useRef } from 'react'
import { authApi } from '../api/auth'

export interface SSEEvent {
  id: number
  type: string
  data: unknown
}

export type SSEConnectionStatus = 'connected' | 'disconnected' | 'reconnecting'

interface SSEOptions {
  /** URL stream relatif (mis. `/api/v1/kitchen/stream`). Token diambil dari auth store. */
  url: string
  onEvent: (event: SSEEvent) => void
  onFullReload?: () => void
  onConnectionChange?: (status: SSEConnectionStatus) => void
  /** Last event id untuk replay; 0 = baru. */
  lastEventId?: number
  /** Set false bila pengguna tidak punya izin stream; hindari 403 berulang. */
  enabled?: boolean
}

const MAX_DELAY = 15_000

/**
 * Hook SSE dengan EventSource, backoff reconnect 1/2/4/8/15 detik,
 * dan Last-Event-ID via query param `last_event_id` (EventSource tidak bisa
 * set header custom, jadi token dikirim sebagai query param `token`).
 *
 * Token SSE berumur pendek (60 detik) diambil dari /auth/sse-token setiap kali
 * koneksi dibuka; EventSource tidak bisa mengirim header custom sehingga token
 * dikirim lewat query param. Access token penuh tidak pernah masuk URL.
 */
export function useSSE({
  url,
  onEvent,
  onFullReload,
  onConnectionChange,
  lastEventId,
  enabled = true,
}: SSEOptions) {
  const handlerRef = useRef(onEvent)
  const fullReloadRef = useRef(onFullReload)
  const connChangeRef = useRef(onConnectionChange)

  useEffect(() => {
    handlerRef.current = onEvent
  })
  useEffect(() => {
    fullReloadRef.current = onFullReload
  })
  useEffect(() => {
    connChangeRef.current = onConnectionChange
  })

  // Koneksi dibuat sekali per (url, lastEventId); callback lewat ref agar
  // perubahan callback di parent tidak trigger reconnect.
  useEffect(() => {
    if (!enabled) {
      connChangeRef.current?.('disconnected')
      return
    }
    let source: EventSource | null = null
    let attempt = 0
    let timer: number | undefined
    let closed = false
    let currentLastId = lastEventId ?? 0

    function retry() {
      connChangeRef.current?.('reconnecting')
      const delay = Math.min(MAX_DELAY, 1000 * 2 ** attempt)
      attempt += 1
      timer = window.setTimeout(() => void open(), delay)
    }

    async function open() {
      if (closed) return

      // Token pendek per koneksi: kalau gagal ambil token, masuk backoff.
      // 401/403 berarti sesi sudah tidak valid; berhenti, jangan reconnect
      // selamanya dengan status "reconnecting" yang menyesatkan.
      let token: string
      try {
        token = (await authApi.sseToken()).data.data.token
      } catch (error) {
        if (closed) return
        const status = (error as { response?: { status?: number } }).response?.status
        if (status === 401 || status === 403) {
          connChangeRef.current?.('disconnected')
          return
        }
        retry()
        return
      }
      if (closed) return

      const target = new URL(url, window.location.origin)
      target.searchParams.set('token', token)
      if (currentLastId > 0) target.searchParams.set('last_event_id', String(currentLastId))

      source = new EventSource(target.toString())

      source.onopen = () => {
        attempt = 0
        connChangeRef.current?.('connected')
      }

      const eventNames = [
        'kitchen.order.created',
        'kitchen.item.status_changed',
        'kitchen.item.voided',
        'order.status_changed',
        'order.payment_status_changed',
        'table.status_changed',
        'ping',
        'full_reload',
      ]
      for (const name of eventNames) {
        source.addEventListener(name, (e: MessageEvent) => {
          if (name === 'full_reload') {
            fullReloadRef.current?.()
            return
          }
          if (name === 'ping') return
          if (e.lastEventId) currentLastId = parseInt(e.lastEventId, 10)
          let data: unknown = null
          if (e.data) {
            try {
              data = JSON.parse(e.data)
            } catch {
              data = e.data
            }
          }
          handlerRef.current({
            id: currentLastId,
            type: name,
            data,
          })
        })
      }

      source.onmessage = (e: MessageEvent) => {
        if (e.lastEventId) currentLastId = parseInt(e.lastEventId, 10)
        let data: unknown = null
        if (e.data) {
          try {
            data = JSON.parse(e.data)
          } catch {
            data = e.data
          }
        }
        handlerRef.current({ id: currentLastId, type: 'message', data })
      }

      source.onerror = () => {
        source?.close()
        if (closed) return
        retry()
      }
    }

    void open()

    return () => {
      closed = true
      connChangeRef.current?.('disconnected')
      window.clearTimeout(timer)
      source?.close()
    }
  }, [url, lastEventId, enabled])
}
