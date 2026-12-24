import { useEffect } from 'preact/hooks'
import { sound } from '../sound'
import { ordinal } from '../text'
import { CodePad } from '../ui/CodePad'
import { useLoop } from '../ui/useLoop'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

const SHORT_MS = 250
const LONG_MS = 1000
const GAP_MS = 400
const PAUSE_MS = 1700
const START_MS = 3400 // before the first digit, if the module does not count them

const Lamp = ({ lit = false }: { lit?: boolean }) => (
  <svg class={`lamp ${lit ? 'lit' : ''}`} viewBox="0 0 100 100" aria-hidden="true">
    <path d="M22 78V48c0-40 56-40 56 0v30z" /><path d="M12 78h76v14H12z" class="base" />
  </svg>
)

const Signal = ({ flashes }: { flashes: boolean[] }) => (
  <span class="signal" role="img" aria-label={flashes.map((long) => (long ? 'long' : 'court')).join(', ')}>{flashes.map((long, i) => <i key={i} class={long ? 'long' : ''} />)}</span>
)

export const morse: ModuleUI<'morse'> = {
  hint: 'Dis si chaque éclair est court ou long. Les chiffres passent en boucle.',

  Mini: () => <Lamp />,

  Panel: ({ view, act }) => {
    // Before each flash the lamp is off, for longer between two digits.
    const pause = (digit: number) => (digit || view.count ? PAUSE_MS : START_MS)
    const steps = view.signals.flatMap((signal, digit) =>
      signal.flatMap((long, i) => [{ digit, on: false, long, ms: i ? GAP_MS : pause(digit) }, { digit, on: true, long, ms: long ? LONG_MS : SHORT_MS }]))
      .map((s) => ({ ...s, ms: (s.ms * view.tempo) / 100 }))
    const at = useLoop(steps.map((s) => s.ms))
    const { digit, on, ms } = steps[at]!
    useEffect(() => {
      if (on) sound.beep(ms)
    }, [at])
    return (
      <div class="morse-panel">
        <div class="lamp-box"><Lamp lit={on} />{view.count && <b>{ordinal(digit + 1)} chiffre</b>}</div>
        <CodePad length={view.signals.length} label="Valider" onSubmit={(code) => act({ code })} />
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <Title>Le code de la lampe</Title>
      <Advice rule="La plus longue pause est avant le premier chiffre.">Ce n’est pas du vrai morse : chaque groupe d’éclairs donne un chiffre.</Advice>
      <ul class="codes">{page.codes.map((c) => <li key={c.digit}><Signal flashes={c.signal} /><b class="digit">{c.digit}</b></li>)}</ul>
    </>
  ),

  note: () => 'tape les chiffres de la lampe à l’envers, du dernier au premier.',

  explain: ({ code }) => `Il fallait taper ${code}.`,
}
