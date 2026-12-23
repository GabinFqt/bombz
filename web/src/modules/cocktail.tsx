import { useEffect, useRef, useState } from 'preact/hooks'
import type { Bottle, Modules, Pour } from '../net/protocol'
import { edgeText } from '../text'
import type { ModuleUI } from './registry'

const BOTTLES: Record<Bottle, { name: string; color: string }> = {
  grenadine: { name: 'Grenadine', color: '#d92b26' },
  pineapple: { name: 'Ananas', color: '#ffc400' },
  mint: { name: 'Menthe', color: '#1fa35c' },
  coconut: { name: 'Coco', color: '#ffffff' },
}
const LEVEL_MS = 650
const LEVEL = 19 // height of a level in the drawing
const BOTTOM = 204

type PanelProps = { view: Modules['cocktail']['view']; act: (action: Pour) => void }

const layer = (from: number, to: number) => ({ y: BOTTOM - to * LEVEL, height: Math.max(0, to - from) * LEVEL })
const reached = (poured: Pour[]) => poured.at(-1)?.level ?? 0

function Glass({ levels, poured, live }: { levels: number; poured: Pour[]; live?: preact.Ref<SVGRectElement> }) {
  return (
    <svg class="glass" viewBox="0 0 136 214" aria-hidden="true">
      <rect x="8" y="4" width="88" height="204" class="empty-glass" />
      {poured.map((p, i) => <rect key={i} x="8" width="88" fill={BOTTLES[p.bottle].color} {...layer(i ? poured[i - 1]!.level : 0, p.level)} />)}
      <rect ref={live} x="8" width="88" height="0" />
      {Array.from({ length: levels }, (_, i) => (
        <g key={i}><path d={`M78 ${BOTTOM - (i + 1) * LEVEL}h22`} /><text x="106" y={BOTTOM - (i + 1) * LEVEL + 5}>{i + 1}</text></g>
      ))}
      <path d="M6 4v202h92V4" class="sides" />
    </svg>
  )
}

function Bar({ view, act }: PanelProps) {
  const live = useRef<SVGRectElement>(null)
  const pour = useRef<{ bottle: Bottle; start: number; frame: number } | null>(null)
  const [pouring, setPouring] = useState<Bottle | null>(null)
  const from = reached(view.poured)

  const level = () => Math.min(view.levels, from + (performance.now() - pour.current!.start) / LEVEL_MS)

  function draw(to: number) {
    const { y, height } = layer(from, to)
    live.current?.setAttribute('y', String(y))
    live.current?.setAttribute('height', String(height))
  }
  function start(bottle: Bottle) {
    if (pour.current) return
    const flow = () => {
      draw(level())
      pour.current!.frame = requestAnimationFrame(flow)
    }
    live.current!.setAttribute('fill', BOTTLES[bottle].color)
    pour.current = { bottle, start: performance.now(), frame: requestAnimationFrame(flow) }
    setPouring(bottle)
  }
  function stop(judge: boolean) {
    if (!pour.current) return
    const { bottle, frame } = pour.current
    const to = Math.round(level())
    cancelAnimationFrame(frame)
    pour.current = null
    setPouring(null)
    if (judge && to > from) act({ bottle, level: to })
    else draw(from) // a drop does not count
  }
  // The drink stays in the glass until the server has judged it.
  useEffect(() => {
    if (!pour.current) draw(from)
  }, [view])
  useEffect(() => () => stop(false), [])

  const isKey = (e: KeyboardEvent) => e.key === ' ' || e.key === 'Enter'
  return (
    <div class="bar-counter">
      <Glass levels={view.levels} poured={view.poured} live={live} />
      <div class="bottles">
        {(Object.keys(BOTTLES) as Bottle[]).map((b) => (
          <button key={b} type="button" class={pouring === b ? 'pouring' : ''} style={{ '--drink': BOTTLES[b].color }}
            onPointerDown={(e) => {
              e.currentTarget.setPointerCapture(e.pointerId)
              start(b)
            }}
            onPointerUp={() => stop(true)}
            onPointerCancel={() => stop(false)}
            onKeyDown={(e) => isKey(e) && start(b)}
            onKeyUp={(e) => isKey(e) && stop(true)}
            onContextMenu={(e) => e.preventDefault()}
          >
            <svg viewBox="0 0 40 60" aria-hidden="true"><path d="M15 3h10v14c0 6 9 7 9 16v22H6V33c0-9 9-10 9-16z" /></svg>
            {BOTTLES[b].name}
          </button>
        ))}
      </div>
    </div>
  )
}

export const cocktail: ModuleUI<'cocktail'> = {
  hint: 'Garde le doigt sur une bouteille pour verser. Lâche au bon niveau\u00a0!',

  Mini: ({ view }) => <Glass levels={view.levels} poured={view.poured} />,

  Panel: ({ view, act }) => (
    <div class="cocktail-panel">
      <p class="drink-name">{view.name}</p>
      <Bar view={view} act={act} />
    </div>
  ),

  Page: ({ page }) => {
    const [at, setAt] = useState<number | null>(null)
    return (
      <>
        <h2>La carte des cocktails</h2>
        <div class="said drinks" role="group" aria-label="Nom du cocktail">
          {page.recipes.map((r, i) => <button key={r.name} type="button" aria-pressed={i === at} onClick={() => setAt(i)}>{r.name}</button>)}
        </div>
        {at === null ? (
          <p>Choisis le nom écrit sur la bombe. Fais-le épeler si besoin !</p>
        ) : (
          <ol class="first">
            {page.recipes[at]!.pours.map((p) => (
              <li key={p.bottle}><i class="drop" style={{ background: BOTTLES[p.bottle].color }} />{BOTTLES[p.bottle].name}<b>jusqu’à {p.level}</b></li>
            ))}
          </ol>
        )}
        <h3>Rupture de stock</h3>
        <p>Si la bombe a {stock(edgeText[page.edge])} : mets <b>{BOTTLES[page.instead].name}</b> à la place de <b>{BOTTLES[page.missing].name}</b>.</p>
      </>
    )
  },

  explain: ({ bottle, level }) => `Il fallait verser ${BOTTLES[bottle].name} jusqu’à ${level}.`,
}

const stock = (edge: string) => (/^(numéro|voyant)/.test(edge) ? `un ${edge}` : edge)
