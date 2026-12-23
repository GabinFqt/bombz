import { GlyphIcon, glyphName } from '../ui/GlyphIcon'
import type { ModuleUI } from './registry'

export const glyphs: ModuleUI<'glyphs'> = {
  hint: 'Quatre touches, un seul ordre. Bon courage pour les décrire.',

  Mini: ({ view }) => (
    <span class="mini-glyphs">
      {view.keys.map((g, i) => <i key={g} class={view.pressed[i] ? 'on' : ''}><GlyphIcon name={g} /></i>)}
    </span>
  ),

  Panel: ({ view, act }) => (
    <div class="glyphs-panel">
      {view.keys.map((g, i) => (
        <button key={g} type="button" class={view.pressed[i] ? 'on' : ''} disabled={view.pressed[i]} onClick={() => act({ key: i })}>
          <GlyphIcon name={g} />
        </button>
      ))}
    </div>
  ),

  Page: ({ page }) => {
    const [even, odd] = page.downIfEven ? ['de haut en bas', 'de bas en haut'] : ['de bas en haut', 'de haut en bas']
    return (
      <>
        <h2>Quelle colonne ?</h2>
        <p>Une seule colonne contient les quatre dessins. Il faut les toucher dans l’ordre de la colonne :</p>
        <ul class="order">
          <li>numéro de série pair : <b>{even}</b></li>
          <li>numéro de série impair : <b>{odd}</b></li>
        </ul>
        <div class="columns">
          {page.columns.map((column, i) => (
            <div key={i}>
              <b>{'ABC'[i]}</b>
              {column.map((g) => <GlyphIcon key={g} name={g} />)}
            </div>
          ))}
        </div>
      </>
    )
  },

  explain: ({ order }) => `Le bon ordre était : ${order.map((g) => glyphName[g]).join(', ')}.`,
}
