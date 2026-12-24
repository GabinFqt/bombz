import { useLayoutEffect, useRef } from 'preact/hooks'

const BRUSH = 84
const COLUMNS = 8
const ROWS = 12
const ENOUGH = 0.62

type Props = { kind: 'soot' | 'coffee'; onClean: () => void }

/** Dirt on the screen, to be rubbed off with a finger. */
export function Grime({ kind, onClean }: Props) {
  const canvas = useRef<HTMLCanvasElement>(null)
  const wiped = useRef(new Set<number>())
  const last = useRef<{ x: number; y: number } | null>(null)

  useLayoutEffect(() => {
    const el = canvas.current!
    el.width = el.clientWidth
    el.height = el.clientHeight
    const ctx = el.getContext('2d')!
    const [base, blot] = kind === 'soot' ? ['#17171c', '#26262e'] : ['#5b3417', '#6f4320']
    ctx.fillStyle = base
    ctx.fillRect(0, 0, el.width, el.height)
    ctx.fillStyle = blot
    for (let i = 0; i < 26; i++) {
      ctx.beginPath()
      ctx.arc(((i * 137) % 100) / 100 * el.width, ((i * 61) % 100) / 100 * el.height, 24 + ((i * 29) % 60), 0, 7)
      ctx.fill()
    }
    ctx.globalCompositeOperation = 'destination-out'
    ctx.lineCap = 'round'
    ctx.lineWidth = BRUSH
  }, [])

  function rub(e: PointerEvent) {
    const el = canvas.current!
    const ctx = el.getContext('2d')!
    const box = el.getBoundingClientRect()
    const to = { x: e.clientX - box.left, y: e.clientY - box.top }
    const from = last.current ?? to
    last.current = to
    ctx.beginPath()
    ctx.moveTo(from.x, from.y)
    ctx.lineTo(to.x, to.y + 0.1)
    ctx.stroke()
    // A coarse grid is enough to know how much has been wiped.
    const steps = Math.ceil(Math.hypot(to.x - from.x, to.y - from.y) / 20) + 1
    for (let i = 0; i <= steps; i++) {
      const x = from.x + ((to.x - from.x) * i) / steps
      const y = from.y + ((to.y - from.y) * i) / steps
      for (const [dx, dy] of [[0, 0], [-28, 0], [28, 0], [0, -28], [0, 28]] as const) {
        const column = Math.floor(((x + dx) / box.width) * COLUMNS)
        const row = Math.floor(((y + dy) / box.height) * ROWS)
        if (column >= 0 && row >= 0 && column < COLUMNS && row < ROWS) wiped.current.add(row * COLUMNS + column)
      }
    }
    if (wiped.current.size >= COLUMNS * ROWS * ENOUGH) onClean()
  }

  return (
    <div class={`grime ${kind}`}>
      <canvas
        ref={canvas}
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId)
          rub(e)
        }}
        onPointerMove={(e) => last.current && rub(e)}
        onPointerUp={() => (last.current = null)}
        onPointerCancel={() => (last.current = null)}
      />
      {/* For keyboards: it only shows when it has the focus. */}
      <button type="button" class="plain" onClick={onClean}>Essuyer</button>
    </div>
  )
}
