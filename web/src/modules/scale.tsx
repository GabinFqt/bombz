import { useState } from 'preact/hooks'
import type { ModuleUI } from './registry'

const Beam = ({ level }: { level: boolean }) => (
  <svg class={`beam ${level ? '' : 'leaning'}`} viewBox="0 0 200 46" aria-hidden="true">
    <path d="M100 8v38M76 44h48" />
    <g><path d="M22 14h156M22 14v24M178 14v24" /><circle cx="100" cy="14" r="8" /></g>
  </svg>
)

export const scale: ModuleUI<'scale'> = {
  hint: 'Mets le même poids à droite. Seuls les experts connaissent les poids.',

  Mini: () => <Beam level={false} />,

  Panel: ({ view, act }) => {
    const [picked, setPicked] = useState<string[]>([])
    const toggle = (name: string) => setPicked(picked.includes(name) ? picked.filter((p) => p !== name) : [...picked, name])
    return (
      <div class="scale-panel">
        <Beam level={picked.length > 0} />
        <div class="pans">
          <ul aria-label="Plateau de gauche">{view.left.map((name) => <li key={name}>{name}</li>)}</ul>
          <ul aria-label="Plateau de droite">{picked.map((name) => <li key={name}>{name}</li>)}</ul>
        </div>
        <div class="mixup-keys">
          {view.choices.map((name) => <button key={name} type="button" aria-pressed={picked.includes(name)} onClick={() => toggle(name)}>{name}</button>)}
        </div>
        <button type="button" class="plain dark" disabled={picked.length === 0} onClick={() => act({ objects: picked })}>Peser</button>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Le poids des choses</h2>
      <p>Demande ce qu’il y a à gauche et additionne. Trouve ensuite, parmi les objets proposés, de quoi faire le même poids à droite.</p>
      <ul class="lines">{page.weights.map((w) => <li key={w.name}>{w.name}<b>{w.kilos} kg</b></li>)}</ul>
    </>
  ),

  explain: ({ objects }) => `Il fallait poser à droite : ${objects.join(' et ')}.`,
}
