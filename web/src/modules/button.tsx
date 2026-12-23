import { useEffect, useRef } from 'preact/hooks'
import type { ButtonColor, ButtonRule } from '../net/protocol'
import { colorName, edgeText } from '../text'
import type { ModuleUI } from './registry'
import { ReadDown, Rules } from './Rules'

function condition({ label, color, edge }: ButtonRule): string {
  if (!label && !color) return 'Dans tous les autres cas'
  const what = label ? `Le mot est ${label}` : `Le bouton est ${colorName[color!]}`
  return edge ? `${what} et ${edgeText[edge]}` : what
}

const RuleButton = ({ label, color }: ButtonRule) => (
  <span class={`rule-button ${color ?? ''}`} aria-hidden="true">{label ?? (color ? '' : '…')}</span>
)

const Todo = ({ hold }: { hold: boolean }) => <b class={`todo ${hold ? 'hold' : ''}`}>{hold ? 'Garder appuyé' : 'Taper vite'}</b>

const capitalized = (s: string) => s[0]!.toUpperCase() + s.slice(1)

export const button: ModuleUI<'button'> = {
  hint: 'Dis le mot et la couleur du bouton. N’y touche pas avant la réponse !',

  // Stacked discs: the button really sticks out of the bomb.
  Mini: ({ view }) => (
    <span class={`mini-button ${view.color}`}>
      {[0, 3, 6, 9, 12, 15].map((z) => <i key={z} style={{ transform: `translateZ(${z}px)` }} />)}
      <b>{view.label}</b>
    </span>
  ),

  Panel: ({ view, act }) => {
    const down = useRef(false)
    const set = (press: boolean) => {
      if (down.current === press) return
      down.current = press
      act({ press })
    }
    // Leaving the module while holding the button lets it go.
    useEffect(() => () => set(false), [])
    const isKey = (e: KeyboardEvent) => e.key === ' ' || e.key === 'Enter'
    return (
      <div class="button-panel">
        <button
          type="button"
          class={`dome ${view.color} ${view.pressed ? 'pressed' : ''}`}
          onPointerDown={(e) => {
            e.currentTarget.setPointerCapture(e.pointerId)
            set(true)
          }}
          onPointerUp={() => set(false)}
          onPointerCancel={() => set(false)}
          onKeyDown={(e) => isKey(e) && set(true)}
          onKeyUp={(e) => isKey(e) && set(false)}
          onBlur={() => set(false)}
          onContextMenu={(e) => e.preventDefault()}
        >
          {view.label}
        </button>
        <div class={`strip ${view.strip ?? ''}`} aria-live="polite">{view.strip ? `Bande ${colorName[view.strip]} : ne lâche pas !` : 'Bande éteinte'}</div>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Taper ou garder appuyé ?</h2>
      <h3>1. Demande le mot et la couleur du bouton</h3>
      <ReadDown />
      <Rules lines={page.rules.map((r) => ({ icon: <RuleButton {...r} />, when: condition(r), then: <Todo hold={r.hold} /> }))} />
      <h3>2. Si on garde appuyé, demande la couleur de la bande</h3>
      <p>On lâche quand le chrono affiche ce chiffre, à n’importe quelle place. Pour un 4 : à 4:17 comme à 2:43.</p>
      <ul class="release">
        {(Object.entries(page.release) as [ButtonColor, number][]).map(([color, digit]) => (
          <li key={color}><i class={color} />{capitalized(colorName[color])}<b>{digit}</b></li>
        ))}
      </ul>
    </>
  ),

  explain: (a) =>
    a.hold
      ? `Il fallait garder le bouton appuyé, puis le lâcher avec un ${a.digit} sur le chrono (bande : ${colorName[a.strip]}).`
      : 'Il fallait juste taper le bouton et le lâcher aussitôt.',
}
