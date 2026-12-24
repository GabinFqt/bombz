import { useEffect, useRef, useState } from 'preact/hooks'
import type { Bottle, Modules, Pour } from '../net/protocol'
import { Choice, Title } from './page'
import type { ModuleUI } from './registry'

const BOTTLES: Record<Bottle, { name: string; color: string }> = {
  grenadine: { name: 'Grenadine', color: '#d92b26' },
  pineapple: { name: 'Ananas', color: '#ffc400' },
  mint: { name: 'Menthe', color: '#1fa35c' },
  coconut: { name: 'Coco', color: '#ffffff' },
}
const BOTTOM = 204
const DEPTH = 190 // of the glass, in the drawing

type PanelProps = { view: Modules['cocktail']['view']; act: (action: Pour) => void }

const layer = (from: number, to: number, levels: number) => ({ y: BOTTOM - (to * DEPTH) / levels, height: (Math.max(0, to - from) * DEPTH) / levels })
const reached = (poured: Pour[]) => poured.at(-1)?.level ?? 0

function Glass({ levels, poured, live }: { levels: number; poured: Pour[]; live?: preact.Ref<SVGRectElement> }) {
  return (
    <svg class="glass" viewBox="0 0 136 214" aria-hidden="true">
      <rect x="8" y="4" width="88" height="204" class="empty-glass" />
      {poured.map((p, i) => <rect key={i} x="8" width="88" fill={BOTTLES[p.bottle].color} {...layer(i ? poured[i - 1]!.level : 0, p.level, levels)} />)}
      <rect ref={live} x="8" width="88" height="0" />
      {Array.from({ length: levels }, (_, i) => (
        <g key={i} transform={`translate(0 ${layer(0, i + 1, levels).y})`}><path d="M78 0h22" /><text x="106" y="5">{i + 1}</text></g>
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

  const level = () => Math.min(view.levels, from + (performance.now() - pour.current!.start) / view.flow)

  function draw(to: number) {
    const { y, height } = layer(from, to, view.levels)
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
  hint: 'Épelle bien le nom. Lâche la bouteille au bon niveau\u00a0!',

  Mini: ({ view }) => <Glass levels={view.levels} poured={view.poured} />,

  Panel: ({ view, act }) => (
    <div class="cocktail-panel">
      <p class="drink-name">{view.name}</p>
      <p class="how">Maintiens une bouteille pour verser</p>
      <Bar view={view} act={act} />
    </div>
  ),

  Page: ({ page }) => (
    <>
      <Title>La carte des cocktails</Title>
      <Choice items={page.recipes} name={(r) => r.name} label="Nom du cocktail" class="said drinks" prompt="Choisis le nom écrit sur la bombe. Fais-le épeler si besoin !">
        {(recipe) => (
          <ol class="first">
            {recipe.pours.map((p) => (
              <li key={p.bottle}><i class="drop" style={{ background: BOTTLES[p.bottle].color }} />{BOTTLES[p.bottle].name}<b>jusqu’à {p.level}</b></li>
            ))}
          </ol>
        )}
      </Choice>
    </>
  ),

  note: (n) => (n.effect === 'swap' ? `dans le verre, remplace ${BOTTLES[n.from as Bottle].name} par ${BOTTLES[n.to as Bottle].name}.` : ''),

  explain: ({ bottle, level }) => `Il fallait verser ${BOTTLES[bottle].name} jusqu’à ${level}.`,
}
