import type { TargetedSubmitEvent } from 'preact'
import { useState } from 'preact/hooks'
import type { JoinError } from '../net/connection'
import { invitedTo, play } from '../store'
import { BigButton, Eyes, IconButton } from '../ui/bits'
import { InstallButton } from '../ui/InstallButton'

const ERRORS: Record<JoinError, string> = {
  notFound: 'Aucune partie avec ce code.',
  full: 'Cette partie est complète.',
  busy: 'Trop de parties en cours, réessaie plus tard.',
  network: 'Le serveur ne répond pas.',
}

export function Home() {
  const [code, setCode] = useState(invitedTo() ?? '')
  const [error, setError] = useState<JoinError | null>(null)
  const [busy, setBusy] = useState(false)

  async function go(code?: string) {
    setBusy(true)
    setError(await play(code))
    setBusy(false)
  }

  function join(e: TargetedSubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    if (code.length === 4) go(code)
  }

  return (
    <main class="home">
      <header>
        <h1>Bombz</h1>
        <p>Un voit la bombe. Les autres ont le manuel. Parlez vite.</p>
      </header>
      <BigBomb />
      <div class="home-actions">
        {error && <p class="error" role="alert">{ERRORS[error]}</p>}
        <BigButton onClick={() => go()} disabled={busy}>Créer une partie</BigButton>
        <form class="join" onSubmit={join}>
          <label for="code">J’ai un code</label>
          <input id="code" inputMode="numeric" autocomplete="off" maxLength={4} placeholder="0000" value={code}
            onInput={(e) => setCode((e.currentTarget.value = e.currentTarget.value.replace(/\D/g, '')))} />
          <IconButton icon="go" type="submit" label="Rejoindre" disabled={busy || code.length !== 4} />
        </form>
        <InstallButton />
      </div>
    </main>
  )
}

const star = (r: number) =>
  Array.from({ length: 18 }, (_, i) => {
    const radius = i % 2 ? r * 0.55 : r
    const angle = (i * Math.PI) / 9
    return `${(radius * Math.sin(angle)).toFixed(1)},${(-radius * Math.cos(angle)).toFixed(1)}`
  }).join(' ')

export const Star = ({ r, fill }: { r: number; fill: string }) => <polygon points={star(r)} fill={fill} />

const BigBomb = () => (
  <svg class="big-bomb" viewBox="4 110 384 475" aria-hidden="true">
    <ellipse cx="195" cy="558" rx="170" ry="22" fill="#c98b00" />
    <path d="M262 182c14-52 68-54 76-10" stroke="#8a5a2b" stroke-width="13" fill="none" stroke-linecap="round" />
    <g transform="translate(336 170)"><g class="spark"><Star r={36} fill="#d92b26" /><Star r={20} fill="#fff" /></g></g>
    <circle cx="195" cy="380" r="176" fill="#1b1b22" />
    <path d="M344 285A176 176 0 0 1 60 494a200 200 0 0 0 284-209z" fill="#0b0b10" />
    <rect x="212" y="176" width="88" height="46" rx="12" transform="rotate(24 256 199)" fill="#35353f" />
    <path d="M58 330c14-50 46-78 82-90" stroke="#5c5c6b" stroke-width="15" stroke-linecap="round" fill="none" />
    <g transform="translate(195 358) scale(1.75)"><Eyes /></g>
    <path d="M150 446c22 24 70 24 94-4" stroke="#fff" stroke-width="10" fill="none" stroke-linecap="round" />
    <path d="M186 461v13c0 15 26 15 26 0v-13z" fill="#d92b26" />
  </svg>
)
