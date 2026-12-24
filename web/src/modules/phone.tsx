import { useEffect } from 'preact/hooks'
import { sound } from '../sound'
import { CodePad } from '../ui/CodePad'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

const RING_MS = 2600

const Handset = () => (
  <svg class="handset" viewBox="0 0 100 70" aria-hidden="true">
    <path d="M26 34h48l12 32H14z" fill="#d92b26" /><path d="M8 28C8-2 92-2 92 28v6H70v-9c-10-6-30-6-40 0v9H8z" fill="#d92b26" /><circle cx="50" cy="50" r="10" fill="#fff" />
  </svg>
)

function useRinging(ringing: boolean, call: number) {
  useEffect(() => {
    if (!ringing) return
    sound.ring()
    const timer = setInterval(sound.ring, RING_MS)
    return () => clearInterval(timer)
  }, [ringing, call])
}

export const phone: ModuleUI<'phone'> = {
  hint: 'Dis qui appelle. On ne répond pas à n’importe qui !',

  Mini: () => <Handset />,

  Panel: ({ view: { caller, call, answered, digits }, act }) => {
    useRinging(!answered, call)
    return (
      <div class="phone-panel">
        <div key={call} class={answered ? '' : 'ringing'}><Handset /></div>
        <p class="drink-name" aria-live="polite">{caller}</p>
        {answered ? (
          <CodePad length={digits} label="Composer" onSubmit={(number) => act({ number })} />
        ) : (
          <div class="calls">
            <button type="button" class="reject" onClick={() => act({ call, pick: 'reject' })}>Raccrocher</button>
            <button type="button" class="answer" onClick={() => act({ call, pick: 'answer' })}>Répondre</button>
          </div>
        )}
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <Title>Le carnet d’adresses</Title>
      <Advice rule="Répondre, puis composer le numéro.">Demande qui appelle. Avec un numéro : on répond, puis on compose ce numéro. Sans numéro : on raccroche, et ça rappelle.</Advice>
      <ul class="lines">{page.callers.map((c) => <li key={c.name}>{c.name}{c.number ? <b>{c.number}</b> : <i>raccrocher</i>}</li>)}</ul>
    </>
  ),

  note: () => 'compose le numéro de téléphone à l’envers.',

  explain: ({ caller, number, answered }) =>
    answered ? `Il fallait composer le ${number}.` : number ? `Il fallait répondre à l’appel : ${caller}.` : `Il fallait raccrocher : ${caller} n’a pas de numéro.`,
}
