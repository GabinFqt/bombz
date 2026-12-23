import { useEffect, useState } from 'preact/hooks'
import type { Status } from '../net/protocol'
import { receivedAt } from '../store'

const SEGMENTS = {
  a: '5,2 23,2 19,7 9,7', b: '25,4 25,22 20,19 20,9', c: '25,26 25,44 20,39 20,29', d: '5,46 23,46 19,41 9,41',
  e: '3,26 3,44 8,39 8,29', f: '3,4 3,22 8,19 8,9', g: '6,24 9,21.5 19,21.5 22,24 19,26.5 9,26.5',
}
const DIGITS = ['abcdef', 'bc', 'abged', 'abgcd', 'fgbc', 'afgcd', 'afgedc', 'abc', 'abcdefg', 'abcdfg']

const Digit = ({ x, value }: { x: number; value: number }) => (
  <g transform={`translate(${x})`}>
    {Object.entries(SEGMENTS).map(([name, points]) => (
      <polygon key={name} points={points} class={DIGITS[value]!.includes(name) ? 'lit' : ''} />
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
export function Timer({ status }: { status: Status }) {
  const [, redraw] = useState(0)
  const { seconds, next } = read(status)
  useEffect(() => {
    if (next === null) return
    const timer = setTimeout(() => redraw((n) => n + 1), Math.max(next, 0) + 5)
    return () => clearTimeout(timer)
  })
  const minutes = Math.floor(seconds / 60)
  const rest = seconds % 60
  return (
    <div class={`timer ${seconds <= 30 ? 'urgent' : ''}`}>
      <svg viewBox="0 0 106 48" role="img" aria-label={`Temps restant ${minutes} min ${rest} s`}>
        <Digit x={0} value={minutes} />
        <rect x="34" y="13" width="6" height="6" class="lit" />
        <rect x="34" y="30" width="6" height="6" class="lit" />
        <Digit x={46} value={Math.floor(rest / 10)} />
        <Digit x={78} value={rest % 10} />
      </svg>
    </div>
  )
}
