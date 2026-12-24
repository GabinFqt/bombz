import { useEffect } from 'preact/hooks'
import type { ButtonColor } from '../net/protocol'
import { sound } from '../sound'
import { colorName, plural } from '../text'
import { Rounds } from '../ui/bits'
import { useLoop } from '../ui/useLoop'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

const COLORS: ButtonColor[] = ['red', 'blue', 'yellow', 'white']
const ON_MS = 480
const OFF_MS = 260
const PAUSE_MS = 1300

/** Plays the flashes in a loop, slowly enough to be safe for everybody's eyes. */
function useFlashes(flashes: ButtonColor[], playing: boolean) {
  const at = useLoop(flashes.flatMap((_, i) => [i ? OFF_MS : PAUSE_MS, ON_MS]), playing)
  const lit = at % 2 ? flashes[(at - 1) / 2] : undefined
  useEffect(() => {
    if (lit) sound.note(COLORS.indexOf(lit))
  }, [at])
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
      <Title>Quelle couleur taper ?</Title>
      <Advice>La bombe joue une suite de couleurs. Pour chacune, donne celle qu’il faut taper à la place. La colonne dépend {page.byRound ? 'de la manche' : 'du nombre d’erreurs, en haut de l’écran'}.</Advice>
      <table class="translate">
        <thead>
          <tr><th scope="col">Flash</th>{page.tables.map((_, i) => <th key={i} scope="col">{page.byRound ? `${i ? `${i + 1}e` : '1re'} manche` : plural(i, 'erreur')}</th>)}</tr>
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

  note: () => 'tape les couleurs du dernier flash au premier.',

  explain: ({ flash, press }) => `Le flash était ${colorName[flash]} : il fallait taper ${colorName[press]}.`,
}
