import type { JSX } from 'preact'
import { useState } from 'preact/hooks'
import { BabyPage } from '../modules/needies'
import { Notes, Style } from '../modules/page'
import { modules } from '../modules/registry'
import type { Kind, ManualPage, Note, NotesPage, PageRef, RoomState } from '../net/protocol'
import { kindName } from '../text'
import { Strikes } from '../ui/bits'
import { QuitButton } from '../ui/QuitButton'
import { Timer } from '../ui/Timer'

export function Manual({ room }: { room: RoomState }) {
  const { manual, status } = room
  const [active, setActive] = useState(0)
  if (!status) return null
  const defuser = room.players.find((p) => p.id === room.defuser)
  const blind = room.level.manual === 'blind'
  const layout = blind ? 'numbers' : (manual?.length ?? 0) > 4 ? 'many' : ''
  return (
    <main class="manual">
      <header class="bar">
        <QuitButton />
        <Timer status={status} />
        <Strikes count={status.strikes} max={status.max} />
      </header>
      {manual ? (
        <Style.Provider value={room.level.manual}>
          <p class="advice" role="status">
            {defuser?.online ? `${defuser.name} voit la bombe, pas toi.${blind ? '' : ' Pose des questions.'}` : `${defuser?.name ?? 'Le démineur'} a perdu la connexion…`}
          </p>
          <nav class={`tabs ${layout}`} aria-label="Pages du manuel">
            {manual.map((ref, i) => (
              <button key={ref.kind} type="button" aria-pressed={i === active} aria-label={pageName(ref)} onClick={() => setActive(i)}>{ref.number ?? pageName(ref)}</button>
            ))}
          </nav>
          <div class="sheets">
            {manual.map((page, i) => (
              <section key={page.kind} class={i === active ? 'active' : ''} aria-label={pageName(page)}>
                {page.number && <p class="folio">Page {page.number}</p>}
                {page.half && <p class="half">Tu n’as que la moitié de cette page. Un autre expert a le reste !</p>}
                <Sheet sheet={page} />
              </section>
            ))}
          </div>
          <Others room={room} />
        </Style.Provider>
      ) : (
        <p class="advice">La partie a commencé sans toi. Tu joueras à la prochaine !</p>
      )}
    </main>
  )
}

function Sheet({ sheet }: { sheet: ManualPage }) {
  if (sheet.kind === 'baby') return <BabyPage page={sheet.page} />
  if (sheet.kind === 'notes') return <FinePrint page={sheet.page} />
  const Page = modules[sheet.kind].Page as (props: { page: unknown }) => JSX.Element
  return (
    <>
      <Page page={sheet.page} />
      {sheet.notes && (
        <>
          <h3>Sauf si la bombe a ceci</h3>
          <Notes notes={sheet.notes} word={wording(sheet.kind)} />
        </>
      )}
    </>
  )
}

const wording = (kind: Kind) => (note: Note) => modules[kind].note?.(note) ?? '?'

/** The exceptions of all pages, in a blind manual. */
const FinePrint = ({ page }: { page: NotesPage }) => (
  <>
    <h2>Les petites lignes</h2>
    <p>Une exception ne compte que si la bombe a ce qui est en gras.</p>
    {(Object.keys(page) as Kind[]).map((kind) => <Notes key={kind} notes={page[kind]!} word={wording(kind)} />)}
  </>
)

const NAMES: Record<PageRef['kind'], string> = { ...kindName, baby: 'Bébé', notes: 'Exceptions' }
const pageName = ({ kind, half, number }: PageRef) => (number ? `page ${number}` : `${NAMES[kind]}${half ? ' (moitié)' : ''}`)

const pageList = (pages: PageRef[]) => (pages[0]?.number ? `les pages ${pages.map((p) => p.number).join(', ')}` : pages.map(pageName).join(', '))

/** Who has the other pages, so that experts know whom to call. */
function Others({ room }: { room: RoomState }) {
  const others = room.players.filter((p) => p.id !== room.you && p.pages?.length)
  if (others.length === 0) return null
  return (
    <ul class="others">
      {others.map((p) => <li key={p.id}><b>{p.name}</b> a {pageList(p.pages!)}</li>)}
    </ul>
  )
}
