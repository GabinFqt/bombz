import type { Command, ServerMessage } from './protocol'

export type Seat = { code: string; token: string }
export type JoinError = 'notFound' | 'full' | 'busy' | 'network'

/** Takes a seat in a room, or opens a new room if there is no code. */
export async function takeSeat(code?: string): Promise<Seat | JoinError> {
  try {
    const url = code ? `/api/rooms/${encodeURIComponent(code)}/players` : '/api/rooms'
    const res = await fetch(url, { method: 'POST', body: '{}' })
    const body = await res.json()
    return res.ok ? body : body.error
  } catch {
    return 'network'
  }
}

/** 'elsewhere' means that this seat is now open in another tab or browser. */
export type Link = 'up' | 'retrying' | 'elsewhere'

type Handlers = {
  message: (m: ServerMessage) => void
  link: (link: Link) => void
}

const RETRY_MS = [300, 1000, 2000, 4000]

/** Keeps a WebSocket open for a seat until close() is called. */
export function connect(seat: Seat, on: Handlers) {
  let ws: WebSocket
  let retries = 0
  let timer = 0
  let hiddenAt = 0
  let closed = false
  let taken = false

  function open() {
    clearTimeout(timer)
    const socket = new WebSocket(`${location.origin.replace(/^http/, 'ws')}/ws`)
    ws = socket
    socket.onopen = () => socket.send(JSON.stringify(seat))
    socket.onmessage = (e) => {
      if (socket !== ws || closed) return
      retries = 0
      on.link('up')
      on.message(JSON.parse(e.data))
    }
    socket.onclose = (e) => {
      if (socket !== ws || closed) return
      // The server only closes cleanly when the seat is taken from elsewhere.
      if (e.code === 1000) {
        taken = true
        return on.link('elsewhere')
      }
      on.link('retrying')
      timer = window.setTimeout(open, RETRY_MS[Math.min(retries++, RETRY_MS.length - 1)])
    }
  }

  function reopen() {
    if (taken) return // or two tabs would fight for the seat
    ws.close()
    open()
  }

  // A phone that wakes up may hold a socket that is dead without knowing it.
  function onVisibility() {
    if (document.hidden) hiddenAt = Date.now()
    else if (ws.readyState !== WebSocket.OPEN || Date.now() - hiddenAt > 5000) reopen()
  }

  document.addEventListener('visibilitychange', onVisibility)
  window.addEventListener('online', reopen)
  open()

  return {
    send(command: Command) {
      if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(command))
    },
    close() {
      closed = true
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', onVisibility)
      window.removeEventListener('online', reopen)
      ws.close()
    },
  }
}
