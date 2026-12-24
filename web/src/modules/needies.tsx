// Modules that are never solved: they wake up and want something, right now.
import type { ComponentChildren, JSX } from 'preact'
import { useState } from 'preact/hooks'
import type { BabyWant, Needy, NeedyKind } from '../net/protocol'
import { sound } from '../sound'
import { Advice, Title } from './page'

type NeedyUI = {
  name: string
  Icon: () => JSX.Element
  Panel: (props: { needy: Needy; give: (gift: string) => void }) => JSX.Element
}

const TURNS = 6 // of the valve, before all the steam is out

const WANTS: Record<BabyWant, { name: string; drawing: ComponentChildren }> = {
  bottle: { name: 'Biberon', drawing: <><path d="M15 20h18v20a5 5 0 0 1-5 5h-8a5 5 0 0 1-5-5z" fill="#fff" /><path d="M13 14h22v6H13zM20 14c0-14 8-14 8 0" fill="#ffc400" /><path d="M15 30h8M15 37h8" /></> },
  teddy: { name: 'Doudou', drawing: <><circle cx="13" cy="13" r="6" fill="#9a6a45" /><circle cx="35" cy="13" r="6" fill="#9a6a45" /><circle cx="24" cy="26" r="16" fill="#9a6a45" /><path d="M18 23v.1M30 23v.1M20 32q4 4 8 0" /></> },
  rattle: { name: 'Hochet', drawing: <><path d="M24 28v17" /><circle cx="24" cy="17" r="12" fill="#d92b26" /><path d="M19 15v.1M27 12v.1M27 21v.1" stroke="#fff" /></> },
  diaper: { name: 'Couche', drawing: <path d="M5 14h38v8c-9 0-12 8-12 16H17c0-8-3-16-12-16z" fill="#fff" /> },
}
const WANT_KEYS = Object.keys(WANTS) as BabyWant[]

export const wantName = (want: BabyWant) => WANTS[want].name.toLowerCase()

const Want = ({ name }: { name: BabyWant }) => <svg class="topping" viewBox="0 0 48 48" aria-hidden="true">{WANTS[name].drawing}</svg>

function Cooker({ give }: { give: (gift: string) => void }) {
  const [turns, setTurns] = useState(0)
  function turn() {
    sound.steam()
    if (turns + 1 === TURNS) give('vent')
    setTurns(turns + 1)
  }
  return <button type="button" class="big red" onClick={turn}>Lâche la vapeur ! {Math.max(0, TURNS - turns)}</button>
}

export const needies: Record<NeedyKind, NeedyUI> = {
  cooker: {
    name: 'Cocotte-minute',
    Icon: () => <svg viewBox="0 0 48 48" aria-hidden="true"><path d="M7 22h34v14a7 7 0 0 1-7 7H14a7 7 0 0 1-7-7z" fill="#c9ccd4" /><path d="M5 22h38M24 22v-8M19 14h10M15 9q-3-3 0-6M33 9q3-3 0-6" /></svg>,
    Panel: Cooker,
  },
  baby: {
    name: 'Bébé',
    Icon: () => <svg viewBox="0 0 48 48" aria-hidden="true"><circle cx="24" cy="26" r="18" fill="#ffd9b0" /><path d="M24 8c-5-6 6-7 3-2M15 23l5 2M33 23l-5 2" /><ellipse cx="24" cy="34" rx="6" ry="5" fill="#d92b26" /></svg>,
    Panel: ({ needy, give }) => (
      <>
        <p class="drink-name">{needy.cry} !</p>
        <div class="wants">
          {WANT_KEYS.map((want) => <button key={want} type="button" onClick={() => give(want)}><Want name={want} />{WANTS[want].name}</button>)}
        </div>
      </>
    ),
  },
}

export const BabyPage = ({ page }: { page: { wants: Record<string, BabyWant> } }) => (
  <>
    <Title>Ce que veut le bébé</Title>
    <Advice rule="Quand il se réveille, il a 25 secondes de patience.">Il se réveille de temps en temps, et n’attend que 25 secondes. Demande son cri au démineur, et dis quoi lui donner.</Advice>
    <ul class="codes three">
      {Object.entries(page.wants).map(([cry, want]) => <li key={cry}><b>{cry}</b><Want name={want} />{WANTS[want].name}</li>)}
    </ul>
  </>
)
