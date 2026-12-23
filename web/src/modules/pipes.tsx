import { useState } from 'preact/hooks'
import type { Modules, PipeTile } from '../net/protocol'
import { colorName } from '../text'
import { GlyphIcon, glyphName } from '../ui/GlyphIcon'
import type { ModuleUI } from './registry'

// Sides of a tile, as bits. A quarter turn clockwise shifts them by one.
const NORTH = 1, EAST = 2, SOUTH = 4, WEST = 8
const SHAPES: Record<PipeTile, number> = { straight: NORTH | SOUTH, bend: NORTH | EAST }
const PATHS: Record<PipeTile, string> = { straight: 'M50-2v104', bend: 'M50-2q0 52 52 52' }

type View = Modules['pipes']['view']

/** Follows the water: which tiles get wet, and which outlet it reaches if none leaks. */
function flow({ tiles, inlet, outlets }: View, turns: number[]) {
  const size = outlets.length
  const wet = new Set<number>()
  let [row, col, from] = [inlet, 0, WEST]
  while (row >= 0 && row < size && col >= 0) {
    if (col === size) return { wet, outlet: row }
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
  return { wet }
}

const Tile = ({ tile, turn }: { tile: PipeTile; turn: number }) => (
  <svg class="pipe" viewBox="0 0 100 100" aria-hidden="true" style={{ transform: `rotate(${turn * 90}deg)` }}><path d={PATHS[tile]} class="outside" /><path d={PATHS[tile]} class="inside" /></svg>
)

function Grid({ view, act }: { view: View; act: (action: Modules['pipes']['action']) => void }) {
  const [turns, setTurns] = useState(view.turns)
  const size = view.outlets.length
  const { wet, outlet } = flow(view, turns)
  return (
    <>
      <div class="pipes">
        {view.outlets.map((glyph, row) => (
          <div key={glyph} class="pipes-row">
            <span>{row === view.inlet && <i class={`valve ${view.valve}`} role="img" aria-label={`Vanne ${colorName[view.valve]}`} />}</span>
            {view.tiles.slice(row * size, (row + 1) * size).map((tile, col) => {
              const cell = row * size + col
              return (
                <button key={cell} type="button" class={wet.has(cell) ? 'wet' : ''} aria-label={`Tuyau ligne ${row + 1}, colonne ${col + 1}`} onClick={() => setTurns(turns.map((t, i) => (i === cell ? t + 1 : t)))}>
                  <Tile tile={tile} turn={turns[cell]!} />
                </button>
              )
            })}
            <span class={outlet === row ? 'reached' : ''}><GlyphIcon name={glyph} /></span>
          </div>
        ))}
      </div>
      <button type="button" class="plain dark" disabled={outlet === undefined} onClick={() => act({ turns: turns.map((t) => t % 4) })}>
        {outlet === undefined ? 'Ça fuit !' : 'Ouvrir la vanne'}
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
      <h2>Où va l’eau ?</h2>
      <p>Demande la couleur de la vanne, à gauche des tuyaux. L’eau doit sortir devant ce dessin :</p>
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

  explain: ({ outlet }) => `Il fallait envoyer l’eau vers ce dessin : ${glyphName[outlet]}.`,
}
