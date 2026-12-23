import type { ComponentChildren } from 'preact'
import type { MoleHat } from '../net/protocol'
import { Rounds } from '../ui/bits'
import { useLoop } from '../ui/useLoop'
import type { ModuleUI } from './registry'

const STEP_MS = 1000

const HATS: Record<MoleHat, { name: string; drawing: ComponentChildren }> = {
  helmet: { name: 'un casque', drawing: <><path d="M22 34c0-32 56-32 56 0z" fill="#ffc400" /><path d="M14 34h72M50 10v14" /></> },
  crown: { name: 'une couronne', drawing: <path d="M26 32 22 8l15 11L50 4l13 15L78 8l-4 24z" fill="#ffc400" /> },
  glasses: { name: 'des lunettes', drawing: <><circle cx="35" cy="46" r="13" fill="#bfe3ff" /><circle cx="65" cy="46" r="13" fill="#bfe3ff" /><path d="M48 44h4" /></> },
  bow: { name: 'un nœud papillon', drawing: <path d="M50 82 28 72v20zM50 82l22-10v20z" fill="#d92b26" /> },
  mohawk: { name: 'une crête', drawing: <path d="M32 28 30 10l12 8 8-16 8 16 12-8-2 18z" fill="#1fa35c" /> },
  mustache: { name: 'une moustache', drawing: <path d="M50 64c-6-7-20-5-24 6 10 5 20 3 24-2 4 5 14 7 24 2-4-11-18-13-24-6z" fill="#1b1b22" /> },
}

const Mole = ({ hat }: { hat: MoleHat }) => (
  <svg class="mole" viewBox="0 0 100 100" aria-hidden="true">
    <path d="M16 100V56c0-46 68-46 68 0v44z" fill="#9a6a45" />
    <circle cx="35" cy="46" r="5" fill="#1b1b22" /><circle cx="65" cy="46" r="5" fill="#1b1b22" />
    <ellipse cx="50" cy="57" rx="9" ry="6" fill="#ff9db5" />
    {HATS[hat].drawing}
  </svg>
)

const Heads = ({ hats }: { hats: MoleHat[] }) => (
  <ul class="codes three">{hats.map((h) => <li key={h}><Mole hat={h} /><b>{HATS[h].name}</b></li>)}</ul>
)

export const moles: ModuleUI<'moles'> = {
  hint: 'Certaines taupes sont gentilles. Demande lesquelles taper !',

  Mini: ({ view }) => <span class="mini-row">{view.moles.slice(0, 3).map((m) => <Mole key={m.hole} hat={m.hat} />)}</span>,

  Panel: ({ view, act }) => {
    const left = view.moles.map((m, i) => ({ ...m, i })).filter((m) => !view.hit[m.i])
    // Two moles are out at any time, and each one stays for two steps.
    const step = useLoop(left.map(() => STEP_MS))
    const out = [left[step % left.length], left[(step + 1) % left.length]]
    return (
      <div class="moles-panel">
        <Rounds done={view.hit.filter(Boolean).length} total={view.goal} />
        <div class="holes">
          {Array.from({ length: view.holes }, (_, hole) => {
            const mole = out.find((m) => m?.hole === hole)
            return (
              <button key={hole} type="button" class={mole ? 'up' : ''} aria-label={mole ? `Taupe avec ${HATS[mole.hat].name}` : 'Trou vide'} onClick={() => mole && act({ mole: mole.i })}>
                {mole && <Mole key={mole.i} hat={mole.hat} />}
              </button>
            )
          })}
        </div>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>La chasse aux taupes</h2>
      <h3>À taper</h3>
      <Heads hats={page.hit} />
      <h3>À laisser tranquilles</h3>
      <Heads hats={page.spare} />
    </>
  ),

  explain: ({ hit }) => `Il fallait seulement taper les taupes avec ${hit.map((h) => HATS[h].name).join(', ')}.`,
}
