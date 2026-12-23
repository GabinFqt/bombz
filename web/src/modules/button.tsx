import { useEffect, useRef } from 'preact/hooks'
import type { ButtonColor, ButtonRule } from '../net/protocol'
import { colorName, edgeText } from '../text'
import type { ModuleUI } from './registry'
import { ReadDown, Rules } from './Rules'

function condition({ label, color, edge }: ButtonRule): string {
  if (!label && !color) return 'Sinon'
  const what = label ? `Il dit « ${label} »` : `Il est ${colorName[color!]}`
  return `${what}${edge ? ` et ${edgeText[edge]}` : ''} ?`
}

const capitalized = (s: string) => s[0]!.toUpperCase() + s.slice(1)

export const button: ModuleUI<'button'> = {
  hint: 'Lis le mot et la couleur avant de toucher à quoi que ce soit.',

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
        <div class={`strip ${view.strip ?? ''}`} aria-live="polite">{view.strip ? `Bande ${colorName[view.strip]}` : 'Bande éteinte'}</div>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Taper ou maintenir ?</h2>
      <ReadDown />
      <Rules lines={page.rules.map((r) => ({ when: condition(r), then: r.hold ? 'Maintiens-le' : 'Tape-le vite' }))} />
      <h3>Si on le maintient</h3>
      <p>Une bande s’allume. Relâche quand le bon chiffre est quelque part sur le chrono.</p>
      <ul class="release">
        {(Object.entries(page.release) as [ButtonColor, number][]).map(([color, digit]) => (
          <li key={color}><i class={color} />{capitalized(colorName[color])}<b>{digit}</b></li>
        ))}
      </ul>
    </>
  ),

  explain: (a) =>
    a.hold
      ? `Il fallait maintenir le bouton, puis le relâcher avec un ${a.digit} sur le chrono (bande : ${colorName[a.strip]}).`
      : 'Il fallait juste taper le bouton, sans le maintenir.',
}
