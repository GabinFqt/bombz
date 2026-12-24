import type { ComponentChildren } from 'preact'
import { useState } from 'preact/hooks'
import type { Modules, MonsterFace, Topping } from '../net/protocol'
import { Rounds } from '../ui/bits'
import { describe, Monster, traits } from '../ui/Monster'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

const TOPPINGS: Record<Topping, { name: string; drawing: ComponentChildren }> = {
  olive: { name: 'olive', drawing: <><circle cx="24" cy="24" r="14" fill="#1b1b22" /><circle cx="24" cy="24" r="5" fill="#d92b26" /></> },
  mushroom: { name: 'champignon', drawing: <path d="M5 26C5 0 43 0 43 26H30v14H18V26z" fill="#f1e3cf" /> },
  pepperoni: { name: 'chorizo', drawing: <><circle cx="24" cy="24" r="17" fill="#d92b26" /><path d="M17 18v.1M29 16v.1M31 28v.1M20 31v.1" stroke="#fff" /></> },
  pineapple: { name: 'ananas', drawing: <><path d="M24 44C8 44 10 16 24 16s16 28 0 28z" fill="#ffc400" /><path d="M24 16 15 5M24 16V3M24 16l9-11" stroke="#0f7a6c" /></> },
  anchovy: { name: 'anchois', drawing: <><path d="M4 24c10-14 24-12 30 0-6 12-20 14-30 0zM34 24l10-9v18z" fill="#8fb3d9" /><path d="M13 22v.1" /></> },
}
const ALL = Object.keys(TOPPINGS) as Topping[]

const Icon = ({ name }: { name: Topping }) => <svg class="topping" viewBox="0 0 48 48" aria-hidden="true">{TOPPINGS[name].drawing}</svg>

const FEATURES: Record<keyof MonsterFace, string> = { eyes: 'ses yeux', top: 'sa tête', mouth: 'sa bouche', skin: 'sa peau', extra: 'son accessoire' }

type PanelProps = { view: Modules['pizza']['view']; act: (action: Modules['pizza']['action']) => void }

function Order({ view, act }: PanelProps) {
  const [slices, setSlices] = useState<(Topping | null)[]>([null, null, null, null])
  const next = (i: number) => setSlices(slices.map((t, j) => (i === j ? ALL[(t ? ALL.indexOf(t) + 1 : 0) % ALL.length]! : t)))
  const ready = slices.filter((t) => t !== null)
  return (
    <>
      <div class="portrait" role="img" aria-label={`Un client avec ${describe(view.face)}`}><Monster {...view} /></div>
      <div class="pizza">
        {slices.map((t, i) => (
          <button key={i} type="button" aria-label={`Part ${i + 1} : ${t ? TOPPINGS[t].name : 'vide'}`} onClick={() => next(i)}>
            <b>{i + 1}</b>{t && <Icon name={t} />}
          </button>
        ))}
      </div>
      <button type="button" class="plain dark" disabled={ready.length < slices.length} onClick={() => act({ round: view.done, slices: ready })}>Servir</button>
    </>
  )
}

export const pizza: ModuleUI<'pizza'> = {
  hint: 'Décris le client. Touche les parts pour les garnir.',

  Mini: () => <svg class="mini-pizza" viewBox="0 0 100 100" aria-hidden="true"><circle cx="50" cy="50" r="42" /><path d="M50 8v84M8 50h84" /></svg>,

  Panel: ({ view, act }) => (
    <div class="pizza-panel">
      {view.rounds > 1 && <Rounds done={view.done} total={view.rounds} />}
      <Order key={view.done} view={view} act={act} />
    </div>
  ),

  Page: ({ page }) => (
    <>
      <Title>Les goûts des clients</Title>
      <Advice>Demande à quoi ressemble le client. Chaque détail donne la garniture d’une part.</Advice>
      {page.tables.map(({ slice, feature, toppings }) => (
        <div key={slice} class="taste">
          <h3>Part {slice} : {FEATURES[feature]}</h3>
          <ul class="codes">
            {Object.entries(toppings).map(([value, t]) => <li key={value}>{(traits[feature] as Record<string, string>)[value]}<Icon name={t} /><b>{TOPPINGS[t].name}</b></li>)}
          </ul>
        </div>
      ))}
    </>
  ),

  note: (n) => (n.effect === 'swap' ? `sur la pizza, remplace ${TOPPINGS[n.from as Topping].name} par ${TOPPINGS[n.to as Topping].name}.` : ''),

  explain: ({ slices }) => `Il fallait servir : ${slices.map((t, i) => `part ${i + 1} ${TOPPINGS[t].name}`).join(', ')}.`,
}
