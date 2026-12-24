import { GlyphIcon, glyphName } from '../ui/GlyphIcon'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

export const glyphs: ModuleUI<'glyphs'> = {
  hint: 'Des touches, un seul ordre. Bon courage pour les décrire.',

  Mini: ({ view }) => (
    <span class={`mini-glyphs ${view.keys.length > 4 ? 'six' : ''}`}>
      {view.keys.map((g, i) => <i key={g} class={view.pressed[i] ? 'on' : ''}><GlyphIcon name={g} /></i>)}
    </span>
  ),

  Panel: ({ view, act }) => (
    <div class={`glyphs-panel ${view.keys.length > 4 ? 'six' : ''}`}>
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
        <Title>Quelle colonne ?</Title>
        <Advice rule="La colonne qui contient tous les dessins donne l’ordre.">Une seule colonne contient tous les dessins des touches. Il faut les toucher dans l’ordre de la colonne :</Advice>
        <ul class="order">
          <li>numéro de série pair : <b>{even}</b></li>
          <li>numéro de série impair : <b>{odd}</b></li>
        </ul>
        <div class="columns" style={{ gridTemplateColumns: `repeat(${page.columns.length}, minmax(0, 1fr))` }}>
          {page.columns.map((column, i) => (
            <div key={i}>
              <b>{'ABCDE'[i]}</b>
              {column.map((g) => <GlyphIcon key={g} name={g} />)}
            </div>
          ))}
        </div>
      </>
    )
  },

  explain: ({ order }) => `Le bon ordre était : ${order.map((g) => glyphName[g]).join(', ')}.`,
}
