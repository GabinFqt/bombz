import { useEffect } from 'preact/hooks'
import { sound } from '../sound'
import { edgeText, ordinal } from '../text'
import { CodePad } from '../ui/CodePad'
import { useLoop } from '../ui/useLoop'
import type { ModuleUI } from './registry'

const SHORT_MS = 250
const LONG_MS = 1000
const GAP_MS = 400
const PAUSE_MS = 1700

const Lamp = ({ lit = false }: { lit?: boolean }) => (
  <svg class={`lamp ${lit ? 'lit' : ''}`} viewBox="0 0 100 100" aria-hidden="true">
    <path d="M22 78V48c0-40 56-40 56 0v30z" /><path d="M12 78h76v14H12z" class="base" />
  </svg>
)

const Signal = ({ flashes }: { flashes: boolean[] }) => (
  <span class="signal" role="img" aria-label={flashes.map((long) => (long ? 'long' : 'court')).join(', ')}>{flashes.map((long, i) => <i key={i} class={long ? 'long' : ''} />)}</span>
)

export const morse: ModuleUI<'morse'> = {
  hint: 'Dis si chaque éclair est court ou long. Il y a trois chiffres, en boucle.',

  Mini: () => <Lamp />,

  Panel: ({ view, act }) => {
    // Before each flash the lamp is off, for longer between two digits.
    const steps = view.signals.flatMap((signal, digit) =>
      signal.flatMap((long, i) => [{ digit, on: false, long, ms: i ? GAP_MS : PAUSE_MS }, { digit, on: true, long, ms: long ? LONG_MS : SHORT_MS }]))
    const at = useLoop(steps.map((s) => s.ms))
    const { digit, on, long } = steps[at]!
    useEffect(() => {
      if (on) sound.beep(long ? LONG_MS : SHORT_MS)
    }, [at])
    return (
      <div class="morse-panel">
        <div class="lamp-box"><Lamp lit={on} /><b>{ordinal(digit + 1)} chiffre</b></div>
        <CodePad length={view.signals.length} label="Valider" onSubmit={(code) => act({ code })} />
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Le code de la lampe</h2>
      <p>Ce n’est pas du vrai morse. Trois éclairs donnent un chiffre, et il y a trois chiffres.</p>
      <ul class="codes">{page.codes.map((c) => <li key={c.digit}><Signal flashes={c.signal} /><b class="digit">{c.digit}</b></li>)}</ul>
      <p>Si la bombe a ceci : <b>{edgeText[page.backwards]}</b>, tape les trois chiffres à l’envers, du dernier au premier.</p>
    </>
  ),

  explain: ({ code }) => `Il fallait taper ${code}.`,
}
