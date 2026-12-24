import { useState } from 'preact/hooks'
import type { ButtonColor, Modules, PipeTile } from '../net/protocol'
import { colorName } from '../text'
import { GlyphIcon, glyphName } from '../ui/GlyphIcon'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

// Sides of a tile, as bits. A quarter turn clockwise shifts them by one.
const NORTH = 1, EAST = 2, SOUTH = 4, WEST = 8
const SHAPES: Record<PipeTile, number> = { straight: NORTH | SOUTH, bend: NORTH | EAST }
const PATHS: Record<PipeTile, string> = { straight: 'M50-2v104', bend: 'M50-2q0 52 52 52' }

type View = Modules['pipes']['view']

/** Follows the water from each valve: which tiles get wet, and the outlets that it reaches. */
function flow({ tiles, valves, outlets }: View, turns: number[]) {
  const size = outlets.length
  const wet = new Set<number>()
  const reached: number[] = []
  for (const valve of valves) {
    let [row, col, from] = [valve.row, 0, WEST]
    while (row >= 0 && row < size && col >= 0) {
      if (col === size) {
        reached.push(row)
        break
      }
      const cell = row * size + col
      const shape = SHAPES[tiles[cell]!]
      const turn = turns[cell]! % 4
      const open = ((shape << turn) | (shape >> (4 - turn))) & 15
      if (!(open & from)) break
      wet.add(cell)
      const exit = open & ~from
      row += exit === SOUTH ? 1 : exit === NORTH ? -1 : 0
      col += exit === EAST ? 1 : exit === WEST ? -1 : 0
      from = ((exit << 2) | (exit >> 2)) & 15
    }
  }
  return { wet, reached }
}

const Tile = ({ tile, turn }: { tile: PipeTile; turn: number }) => (
  <svg class="pipe" viewBox="0 0 100 100" aria-hidden="true" style={{ transform: `rotate(${turn * 90}deg)` }}><path d={PATHS[tile]} class="outside" /><path d={PATHS[tile]} class="inside" /></svg>
)

function Grid({ view, act }: { view: View; act: (action: Modules['pipes']['action']) => void }) {
  const [turns, setTurns] = useState(view.turns)
  const size = view.outlets.length
  const { wet, reached } = flow(view, turns)
  const leaks = reached.length < view.valves.length
  return (
    <>
      <div class="pipes">
        {view.outlets.map((glyph, row) => (
          <div key={glyph} class="pipes-row" style={{ gridTemplateColumns: `26px repeat(${size}, minmax(0, 1fr)) 42px` }}>
            <span>{view.valves.filter((v) => v.row === row).map(({ color }) => <i key={color} class={`valve ${color}`} role="img" aria-label={`Vanne ${colorName[color]}`} />)}</span>
            {view.tiles.slice(row * size, (row + 1) * size).map((tile, col) => {
              const cell = row * size + col
              return (
                <button key={cell} type="button" class={wet.has(cell) ? 'wet' : ''} aria-label={`Tuyau ligne ${row + 1}, colonne ${col + 1}`} onClick={() => setTurns(turns.map((t, i) => (i === cell ? t + 1 : t)))}>
                  <Tile tile={tile} turn={turns[cell]!} />
                </button>
              )
            })}
            <span class={reached.includes(row) ? 'reached' : ''}><GlyphIcon name={glyph} /></span>
          </div>
        ))}
      </div>
      <button type="button" class="plain dark" disabled={leaks} onClick={() => act({ turns: turns.map((t) => t % 4) })}>
        {leaks ? 'Ça fuit !' : view.valves.length > 1 ? 'Ouvrir les vannes' : 'Ouvrir la vanne'}
      </button>
    </>
  )
}

export const pipes: ModuleUI<'pipes'> = {
  hint: 'Touche un tuyau pour le tourner. Demande quelle sortie viser.',

  Mini: ({ view }) => <span class="mini-pipes">{view.tiles.slice(0, 8).map((tile, i) => <Tile key={i} tile={tile} turn={view.turns[i]!} />)}</span>,

  Panel: (props) => <div class="pipes-panel"><Grid {...props} /></div>,

  Page: ({ page }) => (
    <>
      <Title>Où va l’eau ?</Title>
      <Advice rule="L’eau sort devant ce dessin.">Demande la couleur de la vanne, à gauche des tuyaux. L’eau doit sortir devant ce dessin :</Advice>
      <table class="translate routes">
        <thead><tr><th scope="col">Vanne</th><th scope="col">Série paire</th><th scope="col">Série impaire</th></tr></thead>
        <tbody>
          {page.routes.map((r) => (
            <tr key={r.color}><th scope="row"><i class={r.color} />{colorName[r.color]}</th><td><GlyphIcon name={r.even} /></td><td><GlyphIcon name={r.odd} /></td></tr>
          ))}
        </tbody>
      </table>
    </>
  ),

  explain: ({ routes }) => `Il fallait envoyer l’eau ainsi : ${(Object.keys(routes) as ButtonColor[]).map((color) => `vanne ${colorName[color]} vers ${glyphName[routes[color]!]}`).join(', ')}.`,
}
