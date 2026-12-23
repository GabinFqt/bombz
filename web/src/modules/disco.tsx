import { useEffect, useState } from 'preact/hooks'
import type { ButtonColor } from '../net/protocol'
import { sound } from '../sound'
import { colorName, plural } from '../text'
import { Rounds } from '../ui/bits'
import type { ModuleUI } from './registry'

const COLORS: ButtonColor[] = ['red', 'blue', 'yellow', 'white']
const ON_MS = 480
const OFF_MS = 260
const PAUSE_MS = 1500

/** Plays the flashes in a loop, slowly enough to be safe for everybody's eyes. */
function useFlashes(flashes: ButtonColor[], playing: boolean) {
  const [lit, setLit] = useState<ButtonColor | null>(null)
  useEffect(() => {
    if (!playing) return
    let i = 0
    let timer = setTimeout(on, 700)
    function on() {
      setLit(flashes[i]!)
      sound.note(COLORS.indexOf(flashes[i]!))
      timer = setTimeout(off, ON_MS)
    }
    function off() {
      setLit(null)
      i = (i + 1) % flashes.length
      timer = setTimeout(on, i === 0 ? PAUSE_MS : OFF_MS)
    }
    return () => {
      clearTimeout(timer)
      setLit(null)
    }
  }, [flashes.length, playing])
  return lit
}

export const disco: ModuleUI<'disco'> = {
  hint: 'Regarde l’ordre des couleurs. Mais ne tape pas les mêmes !',

  Mini: () => <span class="mini-disco">{COLORS.map((c) => <i key={c} class={c} />)}</span>,

  Panel: ({ view, act }) => {
    const answering = view.entered > 0
    const lit = useFlashes(view.flashes, !answering)
    return (
      <div class="disco-panel">
        <Rounds done={view.done} total={view.rounds} />
        <div class="floor-tiles">
          {COLORS.map((color) => (
            <button key={color} type="button" class={`${color} ${lit === color ? 'lit' : ''}`} onClick={() => {
              sound.note(COLORS.indexOf(color))
              act({ color })
            }}>{colorName[color]}</button>
          ))}
        </div>
        <div class="disco-foot">
          <span aria-live="polite">{answering ? `${view.entered} sur ${view.flashes.length}` : plural(view.flashes.length, 'flash').replace('flashs', 'flashes')}</span>
          <button type="button" class="plain dark" disabled={!answering} onClick={() => act({ restart: true })}>Revoir</button>
        </div>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Quelle couleur taper ?</h2>
      <p>La bombe joue une suite de couleurs. Pour chacune, donne celle qu’il faut taper à la place. La colonne dépend du nombre d’erreurs, en haut de l’écran.</p>
      <table class="translate">
        <thead>
          <tr><th scope="col">Flash</th>{page.tables.map((_, i) => <th key={i} scope="col">{plural(i, 'erreur')}</th>)}</tr>
        </thead>
        <tbody>
          {COLORS.map((flash) => (
            <tr key={flash}>
              <th scope="row"><i class={flash} />{colorName[flash]}</th>
              {page.tables.map((table, i) => <td key={i}><i class={table[flash]} />{colorName[table[flash]]}</td>)}
            </tr>
          ))}
        </tbody>
      </table>
    </>
  ),

  explain: ({ flash, press }) => `Le flash était ${colorName[flash]} : il fallait taper ${colorName[press]}.`,
}
