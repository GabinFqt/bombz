import { useState } from 'preact/hooks'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

const Beam = ({ level }: { level: boolean }) => (
  <svg class={`beam ${level ? '' : 'leaning'}`} viewBox="0 0 200 46" aria-hidden="true">
    <path d="M100 8v38M76 44h48" />
    <g><path d="M22 14h156M22 14v24M178 14v24" /><circle cx="100" cy="14" r="8" /></g>
  </svg>
)

export const scale: ModuleUI<'scale'> = {
  hint: 'Remplis le plateau de droite pour avoir le même poids. Seuls les experts connaissent les poids.',

  Mini: () => <Beam level={false} />,

  Panel: ({ view, act }) => {
    const [picked, setPicked] = useState<string[]>([])
    const missing = view.count - picked.length
    const toggle = (name: string) => setPicked(picked.includes(name) ? picked.filter((p) => p !== name) : [...picked, name])
    return (
      <div class="scale-panel">
        <Beam level={picked.length > 0} />
        <div class="pans">
          <ul aria-label="Plateau de gauche">{view.left.map((name) => <li key={name}>{name}</li>)}</ul>
          <ul aria-label="Plateau de droite">{Array.from({ length: missing }, (_, i) => <li key={i} class="empty">?</li>)}{picked.map((name) => <li key={name}>{name}</li>)}</ul>
        </div>
        <div class="mixup-keys">
          {view.choices.map((name) => <button key={name} type="button" aria-pressed={picked.includes(name)} disabled={missing === 0 && !picked.includes(name)} onClick={() => toggle(name)}>{name}</button>)}
        </div>
        <button type="button" class="plain dark" disabled={missing > 0} onClick={() => act({ objects: picked })}>Peser</button>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <Title>Le poids des choses</Title>
      <Advice rule="Il faut le même poids des deux côtés.">Demande ce qu’il y a à gauche et additionne. Trouve ensuite, parmi les objets proposés, de quoi faire le même poids à droite.</Advice>
      <ul class="lines">{page.weights.map((w) => <li key={w.name}>{w.name}<b>{w.kilos} kg</b></li>)}</ul>
    </>
  ),

  note: (n) => (n.effect === 'heavier' ? `${n.from} pèse ${n.kilos} kg de plus.` : ''),

  explain: ({ objects }) => `Il fallait poser à droite : ${objects.join(', ')}.`,
}
