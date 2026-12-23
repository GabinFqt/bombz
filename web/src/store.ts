// The state of the app: what the server last said, and which module is open.
import { computed, signal } from '@preact/signals'
import { connect, takeSeat, type JoinError, type Link, type Seat } from './net/connection'
import type { Command, Kind, Modules, RoomState } from './net/protocol'

const SEAT_KEY = 'bombz.seat'

export const room = signal<RoomState | null>(null)
export const link = signal<Link>('up')
/** True while a seat saved earlier is being taken back. */
export const resuming = signal(false)
/** Set for a moment after each strike. */
export const angry = signal(false)
export const openSlot = signal<number | null>(null)
/** When the last state arrived, on the performance.now() clock. */
export let receivedAt = 0

export const me = computed(() => room.value?.players.find((p) => p.id === room.value?.you))
export const isHost = computed(() => room.value !== null && room.value.host === room.value.you)
export const isDefuser = computed(() => room.value !== null && room.value.defuser === room.value.you)

let connection: ReturnType<typeof connect> | null = null
let calmDown = 0

export const send = (command: Command) => connection?.send(command)

export function act<K extends Kind>(slot: number, action: Modules[K]['action']) {
  send({ type: 'act', slot, action })
}

function receive(next: RoomState) {
  const before = room.value
  receivedAt = performance.now()
  resuming.value = false
  if (next.phase !== 'playing') openSlot.value = null
  const strikes = next.status?.strikes ?? 0
  if (before?.status && strikes > before.status.strikes) {
    angry.value = true
    navigator.vibrate?.(250)
    clearTimeout(calmDown)
    calmDown = window.setTimeout(() => (angry.value = false), 1600)
  }
  room.value = next
}

function sit(seat: Seat) {
  localStorage.setItem(SEAT_KEY, JSON.stringify(seat))
  history.replaceState(null, '', `#${seat.code}`)
  connection?.close()
  connection = connect(seat, {
    message: (m) => (m.type === 'state' ? receive(m) : forget()),
    link: (value) => (link.value = value),
  })
}

function forget() {
  connection?.close()
  connection = null
  localStorage.removeItem(SEAT_KEY)
  history.replaceState(null, '', location.pathname)
  room.value = null
  resuming.value = false
  link.value = 'up'
}

/** Joins the room with that code, or creates one. Returns why it failed. */
export async function play(code?: string): Promise<JoinError | null> {
  const seat = await takeSeat(code)
  if (typeof seat === 'string') return seat
  sit(seat)
  return null
}

export function leave() {
  send({ type: 'leave' })
  forget()
}

/** The room code in an invitation link such as https://…/#4827. */
export const invitedTo = () => /^#(\d{4})$/.exec(location.hash)?.[1]

/** Takes the saved seat back after a reload, unless invited elsewhere. */
export function resume() {
  try {
    const seat: Seat | null = JSON.parse(localStorage.getItem(SEAT_KEY) ?? 'null')
    const invitation = invitedTo()
    if (!seat || (invitation && invitation !== seat.code)) return
    resuming.value = true
    sit(seat)
  } catch {
    localStorage.removeItem(SEAT_KEY)
  }
}

// An open module is a history entry, so that the back gesture closes it.
export function openModule(slot: number) {
  history.pushState({ slot }, '')
  openSlot.value = slot
}

export function closeModule() {
  if (history.state?.slot !== undefined) history.back()
  else openSlot.value = null
}

window.addEventListener('popstate', () => (openSlot.value = null))
