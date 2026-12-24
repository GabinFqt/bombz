import { useEffect, useRef, useState } from 'preact/hooks'
import type { Status } from '../net/protocol'
import { sound } from '../sound'
import { receivedAt, room } from '../store'

const SEGMENTS = {
  a: '5,2 23,2 19,7 9,7', b: '25,4 25,22 20,19 20,9', c: '25,26 25,44 20,39 20,29', d: '5,46 23,46 19,41 9,41',
  e: '3,26 3,44 8,39 8,29', f: '3,4 3,22 8,19 8,9', g: '6,24 9,21.5 19,21.5 22,24 19,26.5 9,26.5',
}
const DIGITS = ['abcdef', 'bc', 'abged', 'abgcd', 'fgbc', 'afgcd', 'afgedc', 'abc', 'abcdefg', 'abcdfg']

const Digit = ({ x, value }: { x: number; value: number | null }) => (
  <g transform={`translate(${x})`}>
    {Object.entries(SEGMENTS).map(([name, points]) => (
      <polygon key={name} points={points} class={(value === null ? 'g' : DIGITS[value]!).includes(name) ? 'lit' : ''} />
    ))}
  </g>
)

/** Whole seconds on display, and the time before they change. */
function read(status: Status) {
  const left = Math.max(0, status.leftMs - (performance.now() - receivedAt) * status.rate)
  const seconds = Math.ceil(left / 1000)
  return { seconds, next: seconds > 0 ? (left - (seconds - 1) * 1000) / status.rate : null }
}

/** The countdown. It only redraws when the seconds change. */
export function Timer({ status, ticking = false }: { status: Status; ticking?: boolean }) {
  const [, redraw] = useState(0)
  const { seconds, next } = read(status)
  useEffect(() => {
    if (next === null) return
    const timer = setTimeout(() => redraw((n) => n + 1), Math.max(next, 0) + 5)
    return () => clearTimeout(timer)
  })
  // Not on the first render: opening a module must not add a tick.
  const last = useRef(seconds)
  useEffect(() => {
    if (ticking && last.current !== seconds) sound.tick(seconds, status.rate)
    last.current = seconds
  }, [seconds])
  const broken = room.value?.glitch?.kind === 'clock'
  const show = (digit: number) => (broken ? null : digit)
  const minutes = Math.floor(seconds / 60)
  const rest = seconds % 60
  const left = minutes >= 10 ? -32 : 0 // room for one more digit
  return (
    <div class={`timer ${seconds <= 30 && !broken ? 'urgent' : ''}`}>
      <svg viewBox={`${left} 0 ${106 - left} 48`} role="img" aria-label={broken ? 'Chrono en panne' : `Temps restant ${minutes} min ${rest} s`}>
        {left < 0 && <Digit x={left} value={show(Math.floor(minutes / 10))} />}
        <Digit x={0} value={show(minutes % 10)} />
        <rect x="34" y="13" width="6" height="6" class="lit" />
        <rect x="34" y="30" width="6" height="6" class="lit" />
        <Digit x={46} value={show(Math.floor(rest / 10))} />
        <Digit x={78} value={show(rest % 10)} />
      </svg>
    </div>
  )
}
