import type { ComponentChildren } from 'preact'
import type { MoleThing } from '../net/protocol'
import { Rounds } from '../ui/bits'
import { useLoop } from '../ui/useLoop'
import { Title } from './page'
import type { ModuleUI } from './registry'

const THINGS: Record<MoleThing, { name: string; drawing: ComponentChildren }> = {
  helmet: { name: 'un casque', drawing: <><path d="M22 34c0-32 56-32 56 0z" fill="#ffc400" /><path d="M14 34h72M50 10v14" /></> },
  crown: { name: 'une couronne', drawing: <path d="M26 32 22 8l15 11L50 4l13 15L78 8l-4 24z" fill="#ffc400" /> },
  glasses: { name: 'des lunettes', drawing: <><circle cx="35" cy="46" r="13" fill="#bfe3ff" /><circle cx="65" cy="46" r="13" fill="#bfe3ff" /><path d="M48 44h4" /></> },
  bow: { name: 'un nœud papillon', drawing: <path d="M50 82 28 72v20zM50 82l22-10v20z" fill="#d92b26" /> },
  mohawk: { name: 'une crête', drawing: <path d="M32 28 30 10l12 8 8-16 8 16 12-8-2 18z" fill="#1fa35c" /> },
  mustache: { name: 'une moustache', drawing: <path d="M50 64c-6-7-20-5-24 6 10 5 20 3 24-2 4 5 14 7 24 2-4-11-18-13-24-6z" fill="#1b1b22" /> },
}

const Mole = ({ outfit }: { outfit: MoleThing[] }) => (
  <svg class="mole" viewBox="0 0 100 100" aria-hidden="true">
    <path d="M16 100V56c0-46 68-46 68 0v44z" fill="#9a6a45" />
    <circle cx="35" cy="46" r="5" fill="#1b1b22" /><circle cx="65" cy="46" r="5" fill="#1b1b22" />
    <ellipse cx="50" cy="57" rx="9" ry="6" fill="#ff9db5" />
    {outfit.map((thing) => <g key={thing}>{THINGS[thing].drawing}</g>)}
  </svg>
)

const describe = (outfit: MoleThing[]) => outfit.map((thing) => THINGS[thing].name).join(' et ')

const Heads = ({ outfits }: { outfits: MoleThing[][] }) => (
  <ul class="codes three">{outfits.map((o) => <li key={o.join()}><Mole outfit={o} /><b>{describe(o)}</b></li>)}</ul>
)

export const moles: ModuleUI<'moles'> = {
  hint: 'Certaines taupes sont gentilles. Demande lesquelles taper !',

  Mini: ({ view }) => <span class="mini-row">{view.moles.slice(0, 3).map((m) => <Mole key={m.hole} outfit={m.outfit} />)}</span>,

  Panel: ({ view, act }) => {
    const left = view.moles.map((m, i) => ({ ...m, i })).filter((m) => !view.hit[m.i])
    // Two moles are out at any time, and each one stays for two steps.
    const step = useLoop(left.map(() => view.pace))
    const out = [left[step % left.length], left[(step + 1) % left.length]]
    return (
      <div class="moles-panel">
        <Rounds done={view.hit.filter(Boolean).length} total={view.goal} />
        <div class="holes">
          {Array.from({ length: view.holes }, (_, hole) => {
            const mole = out.find((m) => m?.hole === hole)
            return (
              <button key={hole} type="button" class={mole ? 'up' : ''} aria-label={mole ? `Taupe avec ${describe(mole.outfit)}` : 'Trou vide'} onClick={() => mole && act({ mole: mole.i })}>
                {mole && <Mole key={mole.i} outfit={mole.outfit} />}
              </button>
            )
          })}
        </div>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <Title>La chasse aux taupes</Title>
      <h3>À taper</h3>
      <Heads outfits={page.hit} />
      <h3>À laisser tranquilles</h3>
      {/* On harder bombs, all other pairs would be too much of a help. */}
      {page.spare[0]!.length > 1 ? <p>Toutes les autres.</p> : <Heads outfits={page.spare} />}
    </>
  ),

  note: () => 'pour les taupes, c’est l’inverse : tape les autres, laisse celles de la liste.',

  explain: ({ hit }) => `Il fallait seulement taper les taupes avec ${hit.map(describe).join(', ou ')}.`,
}
