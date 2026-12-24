// The state of the app: what the server last said, and which module is open.
import { computed, signal } from '@preact/signals'
import { connect, takeSeat, type JoinError, type Link, type Seat } from './net/connection'
import type { Command, Kind, Modules, RoomState } from './net/protocol'
import { needsGuide, nextLevel, record } from './progress'
import { sound } from './sound'

const SEAT_KEY = 'bombz.seat'

export const room = signal<RoomState | null>(null)
export const link = signal<Link>('up')
/** True while a seat saved earlier is being taken back. */
export const resuming = signal(false)
/** Set for a moment after each strike. */
export const angry = signal(false)
export const openSlot = signal<number | null>(null)
/** A full-screen page on top of the lobby or of the home screen. */
export const layer = signal<'levels' | 'guide' | null>(null)
/** When the last state arrived, on the performance.now() clock. */
export let receivedAt = 0

export const me = computed(() => room.value?.players.find((p) => p.id === room.value?.you))
export const isHost = computed(() => room.value !== null && room.value.host === room.value.you)
export const isDefuser = computed(() => room.value !== null && room.value.defuser === room.value.you)

let connection: ReturnType<typeof connect> | null = null
let calmDown = 0
/** Just created: the host starts with the first level they have not won. */
let brandNew = false

export const send = (command: Command) => connection?.send(command)

export function act<K extends Kind>(slot: number, action: Modules[K]['action']) {
  send({ type: 'act', slot, action })
}

function receive(next: RoomState) {
  const before = room.value
  receivedAt = performance.now()
  resuming.value = false
  if (next.phase !== 'playing') openSlot.value = null
  if (next.phase !== 'lobby' && layer.value === 'levels') layer.value = null
  if (before) react(before, next)
  if (brandNew && next.levels) {
    brandNew = false
    const level = nextLevel(next.levels)
    if (level && level !== next.level.id) send({ type: 'setLevel', level })
  }
  room.value = next
}

/** Sounds, vibrations and records, when something has just happened. */
function react(before: RoomState, next: RoomState) {
  if (next.phase !== before.phase) {
    if (next.phase === 'playing') sound.start()
    if (next.phase === 'ended' && next.result) {
      record(next.result)
      if (next.result.won) sound.win()
      else {
        sound.boom()
        navigator.vibrate?.([400, 80, 700])
      }
    }
    return
  }
  if (!before.status || !next.status) return
  if (next.status.solved > before.status.solved) sound.solve()
  if (next.glitch && next.glitch.id !== before.glitch?.id) sound.glitch()
  if (next.bomb?.needies.some((n, i) => n.awake && !before.bomb?.needies[i]?.awake)) {
    sound.needy()
    navigator.vibrate?.([120, 80, 120])
  }
  if (next.status.strikes > before.status.strikes) {
    sound.strike()
    navigator.vibrate?.(250)
    angry.value = true
    clearTimeout(calmDown)
    calmDown = window.setTimeout(() => (angry.value = false), 1600)
  }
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
  layer.value = null
  resuming.value = false
  link.value = 'up'
}

/** Joins the room with that code, or creates one. Returns why it failed. */
export async function play(code?: string): Promise<JoinError | null> {
  const seat = await takeSeat(code)
  if (typeof seat === 'string') return seat
  brandNew = !code
  sit(seat)
  if (needsGuide()) openLayer('guide')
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

// Modules and layers are history entries, so that the back gesture closes them.
export function openModule(slot: number) {
  history.pushState({ over: true }, '')
  openSlot.value = slot
}

export function openLayer(name: 'levels' | 'guide') {
  history.pushState({ over: true }, '')
  layer.value = name
}

function closeAll() {
  openSlot.value = null
  layer.value = null
}

/** Closes the open module or layer. */
export function closeLayer() {
  if (history.state?.over) history.back()
  else closeAll()
}

window.addEventListener('popstate', closeAll)
