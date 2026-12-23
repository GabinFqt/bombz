import type { JSX } from 'preact'
import { useState } from 'preact/hooks'
import { modules } from '../modules/registry'
import type { PageRef, RoomState } from '../net/protocol'
import { kindName } from '../text'
import { Strikes } from '../ui/bits'
import { QuitButton } from '../ui/QuitButton'
import { Timer } from '../ui/Timer'

export function Manual({ room }: { room: RoomState }) {
  const { manual, status } = room
  const [active, setActive] = useState(0)
  if (!status) return null
  const defuser = room.players.find((p) => p.id === room.defuser)
  return (
    <main class="manual">
      <header class="bar">
        <QuitButton />
        <Timer status={status} />
        <Strikes count={status.strikes} />
      </header>
      {manual ? (
        <>
          <p class="advice" role="status">
            {defuser?.online ? `${defuser.name} voit la bombe, pas toi. Pose des questions.` : `${defuser?.name ?? 'Le démineur'} a perdu la connexion…`}
          </p>
          <nav class={`tabs ${manual.length > 4 ? 'many' : ''}`} aria-label="Pages du manuel">
            {manual.map(({ kind }, i) => (
              <button key={kind} type="button" aria-pressed={i === active} onClick={() => setActive(i)}>{kindName[kind]}</button>
            ))}
          </nav>
          <div class="sheets">
            {manual.map(({ kind, half, page }, i) => {
              const Page = modules[kind].Page as (props: { page: unknown }) => JSX.Element
              return <section key={kind} class={i === active ? 'active' : ''} aria-label={kindName[kind]}>
                {half && <p class="half">Tu n’as que la moitié de cette page. Un autre expert a le reste !</p>}
                <Page page={page} />
              </section>
            })}
          </div>
          <Others room={room} />
        </>
      ) : (
        <p class="advice">La partie a commencé sans toi. Tu joueras à la prochaine !</p>
      )}
    </main>
  )
}

const pageName = ({ kind, half }: PageRef) => `${kindName[kind]}${half ? ' (moitié)' : ''}`

/** Who has the other pages, so that experts know whom to call. */
function Others({ room }: { room: RoomState }) {
  const others = room.players.filter((p) => p.id !== room.you && p.pages?.length)
  if (others.length === 0) return null
  return (
    <ul class="others">
      {others.map((p) => <li key={p.id}><b>{p.name}</b> a {p.pages!.map(pageName).join(', ')}</li>)}
    </ul>
  )
}
