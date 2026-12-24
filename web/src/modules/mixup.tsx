import { Rounds } from '../ui/bits'
import { Advice, Choice, Title } from './page'
import type { ModuleUI } from './registry'

export const mixup: ModuleUI<'mixup'> = {
  hint: 'Lis l’écran, puis les touches. Et épelle !',

  Mini: ({ view }) => (
    <span class="mini-mixup">
      <b>{view.screen}</b>
      {view.keys.slice(0, 6).map((k) => <i key={k}>{k}</i>)}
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

  Page: ({ page }) => (
    <>
      <Title>Que dit l’écran ?</Title>
      <Choice items={page.entries} name={({ screen }) => screen || 'écran éteint'} label="Mot sur l’écran"
        prompt="Choisis le mot affiché sur l’écran de la bombe. Attention, certains se prononcent pareil !">
        {({ order }) => (
          <>
            <Advice>Demande ces mots dans l’ordre. Le premier présent sur les touches est le bon.</Advice>
            <ol class="first words">{order.map((w) => <li key={w}>{w}</li>)}</ol>
          </>
        )}
      </Choice>
    </>
  ),

  explain: ({ screen, key }) => `${screen ? `Quand l’écran disait ${screen}` : 'Quand l’écran était éteint'}, il fallait toucher ${key}.`,
}
