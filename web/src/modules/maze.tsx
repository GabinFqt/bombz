import type { ComponentChildren } from 'preact'
import { useEffect } from 'preact/hooks'
import type { Direction, MazeMark, MazePlan } from '../net/protocol'
import { directionText } from '../text'
import { Eyes, IconButton } from '../ui/bits'
import { GlyphIcon, glyphName } from '../ui/GlyphIcon'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

const CELL = 50
const EDGE: Record<Direction, string> = { up: 'M0 0h50', down: 'M0 50h50', left: 'M0 0v50', right: 'M50 0v50' }
const KEYS: Record<string, Direction> = { ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right' }
const PAD = [['left', 'back'], ['up', 'up'], ['down', 'down'], ['right', 'next']] as const

const cellName = (cell: number, size: number) => `${'ABCDEFGHIJ'[cell % size]}${Math.floor(cell / size) + 1}`

type BoardProps = { size: number; marks: MazeMark[]; labels?: boolean; children: ComponentChildren }

/** The grid that both sides see, with its doodles. */
function Board({ size, marks, labels = true, children }: BoardProps) {
  const side = size * CELL
  const margin = labels ? 26 : 4
  const range = Array.from({ length: size }, (_, i) => i)
  return (
    <svg class="maze" viewBox={`${-margin} ${-margin} ${side + margin + 4} ${side + margin + 4}`}>
      <rect width={side} height={side} rx="6" class="floor-plan" />
      {range.flatMap((y) => range.map((x) => <circle key={`${x}${y}`} cx={x * CELL + 25} cy={y * CELL + 25} r="3.5" class="spot" />))}
      {labels && range.map((i) => (
        <g key={i} class="label">
          <text x={i * CELL + 25} y="-8">{'ABCDEFGHIJ'[i]}</text>
          <text x="-14" y={i * CELL + 32}>{i + 1}</text>
        </g>
      ))}
      {marks.map(({ glyph, cell }) => <GlyphIcon key={cell} name={glyph} {...place(cell, size, 36)} width={36} height={36} />)}
      {children}
    </svg>
  )
}

/** Where to draw something of that width, in the middle of a cell. */
const place = (cell: number, size: number, width: number) => ({
  x: (cell % size) * CELL + (CELL - width) / 2,
  y: Math.floor(cell / size) * CELL + (CELL - width) / 2,
})

const Walls = ({ size, walls }: { size: number; walls: { cell: number; side: Direction }[] }) => (
  <>{walls.map(({ cell, side }) => <path key={`${cell}${side}`} class="wall" d={EDGE[side]} transform={`translate(${place(cell, size, CELL).x} ${place(cell, size, CELL).y})`} />)}</>
)

function wallsOf({ east, south }: MazePlan, size: number) {
  const walls: { cell: number; side: Direction }[] = []
  east.forEach((wall, cell) => wall && cell % size < size - 1 && walls.push({ cell, side: 'right' }))
  south.forEach((wall, cell) => wall && cell < size * (size - 1) && walls.push({ cell, side: 'down' }))
  return walls
}

function Pieces({ size, pawn, exit }: { size: number; pawn: number; exit: number }) {
  const at = place(pawn, size, 0)
  const goal = place(exit, size, 0)
  return (
    <>
      <path class="goal" d="M-9 17v-32h22l-6 8 6 8H-9" transform={`translate(${goal.x} ${goal.y})`} />
      <g class="pawn" style={{ transform: `translate(${at.x}px, ${at.y}px)` }}><circle r="19" /><g transform="scale(.36)"><Eyes /></g></g>
    </>
  )
}

export const maze: ModuleUI<'maze'> = {
  hint: 'Rejoins le drapeau. Les murs sont là, mais toi, tu ne les vois pas.',

  Mini: ({ view }) => <Board size={view.size} marks={view.marks} labels={false}><Pieces {...view} /></Board>,

  Panel: ({ view, act }) => {
    useEffect(() => {
      const onKey = (e: KeyboardEvent) => {
        const move = KEYS[e.key]
        if (!move) return
        e.preventDefault()
        act({ move })
      }
      window.addEventListener('keydown', onKey)
      return () => window.removeEventListener('keydown', onKey)
    })
    const marks = view.marks.map((m) => `${glyphName[m.glyph]} en ${cellName(m.cell, view.size)}`).join(', ')
    return (
      <div class="maze-panel">
        <div role="img" aria-label={`Tu es en ${cellName(view.pawn, view.size)}, le drapeau en ${cellName(view.exit, view.size)}. Dessins : ${marks}.`}>
          <Board size={view.size} marks={view.marks}>
            <Walls size={view.size} walls={view.bumps} />
            <Pieces {...view} />
          </Board>
        </div>
        <div class="pad">
          {PAD.map(([move, icon]) => <IconButton key={move} icon={icon} class="dark" label={`Aller ${directionText[move]}`} onClick={() => act({ move })} />)}
        </div>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <Title>Les plans du labyrinthe</Title>
      <Advice rule="Les dessins disent quel plan est le bon.">Demande quels dessins sont sur la grille : ils disent quel plan est le bon. Puis demande la case du départ et celle du drapeau, et guide. Toucher un mur coûte une erreur.</Advice>
      {page.plans.map((plan, i) => (
        <div key={i} class="plan"><Board size={page.size} marks={plan.marks}><Walls size={page.size} walls={wallsOf(plan, page.size)} /></Board></div>
      ))}
    </>
  ),

  explain: ({ move }) => `Il y avait un mur. De cette case, il fallait aller ${directionText[move]}.`,
}
