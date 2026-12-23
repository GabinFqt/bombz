import { useState } from 'preact/hooks'
import { Rounds } from '../ui/bits'
import type { ModuleUI } from './registry'

export const mixup: ModuleUI<'mixup'> = {
  hint: 'Lis l’écran, puis les touches. Et épelle !',

  Mini: ({ view }) => (
    <span class="mini-mixup">
      <b>{view.screen}</b>
      {view.keys.map((k) => <i key={k}>{k}</i>)}
    </span>
  ),

  Panel: ({ view, act }) => (
    <div class="mixup-panel">
      <div class="screen" aria-live="polite" aria-label={view.screen ? `Écran : ${view.screen}` : 'L’écran n’affiche rien'}>{view.screen}</div>
      <Rounds done={view.done} total={view.rounds} />
      <div class="mixup-keys">
        {view.keys.map((k) => <button key={k} type="button" onClick={() => act({ round: view.done, key: k })}>{k}</button>)}
      </div>
    </div>
  ),

  Page: ({ page }) => {
    const [at, setAt] = useState<number | null>(null)
    return (
      <>
        <h2>Que dit l’écran ?</h2>
        <div class="said" role="group" aria-label="Mot sur l’écran">
          {page.entries.map(({ screen }, i) => (
            <button key={screen} type="button" class={screen ? '' : 'blank'} aria-pressed={i === at} onClick={() => setAt(i)}>{screen || 'écran éteint'}</button>
          ))}
        </div>
        {at === null ? (
          <p>Choisis le mot affiché sur l’écran de la bombe. Attention, certains se prononcent pareil !</p>
        ) : (
          <>
            <p>Demande ces mots dans l’ordre. Le premier présent sur les touches est le bon.</p>
            <ol class="first">{page.entries[at]!.order.map((w) => <li key={w}>{w}</li>)}</ol>
          </>
        )}
      </>
    )
  },

  explain: ({ screen, key }) => `${screen ? `Quand l’écran disait ${screen}` : 'Quand l’écran était éteint'}, il fallait toucher ${key}.`,
}
