import { useState } from 'preact/hooks'
import type { Kind, Level, RoomState } from '../net/protocol'
import { daily, stars } from '../progress'
import { closeLayer, send } from '../store'
import { chapters, dayText, kindName, levelText, plural } from '../text'
import { BigButton, IconButton } from '../ui/bits'

const TABS = { story: 'Chapitres', daily: 'Du jour', custom: 'Sur mesure' }
type Tab = keyof typeof TABS

function choose(level: string, custom?: Level) {
  send({ type: 'setLevel', level, custom })
  closeLayer()
}

/** Where the host picks the next bomb. */
export function LevelMenu({ room }: { room: RoomState }) {
  const current = room.level.id
  const [tab, setTab] = useState<Tab>(current === 'daily' || current === 'custom' ? current : 'story')
  const levels = room.levels ?? []
  return (
    <main class="layer level-menu">
      <header class="row">
        <IconButton icon="back" label="Revenir au salon" class="dark" onClick={closeLayer} />
        <h1>Quelle bombe ?</h1>
      </header>
      <nav class="tabs" aria-label="Type de bombe">
        {(Object.keys(TABS) as Tab[]).map((t) => <button key={t} type="button" aria-pressed={t === tab} onClick={() => setTab(t)}>{TABS[t]}</button>)}
      </nav>
      {tab === 'story' && <Story levels={levels} current={current} />}
      {tab === 'daily' && <Daily level={levels.find((l) => l.date)} />}
      {tab === 'custom' && <Custom levels={levels} from={current === 'custom' ? room.level : undefined} />}
    </main>
  )
}

export const Stars = ({ count }: { count: number }) => (
  <span class="stars" role="img" aria-label={`${plural(count, 'étoile')} sur 3`}>
    {[0, 1, 2].map((i) => <svg key={i} viewBox="0 0 24 24" class={i < count ? 'on' : ''}><path d="M12 2l3 7 7 .6-5.4 4.7 1.7 7.2L12 17.6 5.7 21.5l1.7-7.2L2 9.6 9 9z" /></svg>)}
  </span>
)

function Story({ levels, current }: { levels: Level[]; current: string }) {
  const done = stars()
  return (
    <>
      {chapters.map(({ title, text }, i) => {
        const chapter = levels.filter((l) => l.id.startsWith(`${i + 1}-`))
        const fresh = chapter[0]?.fresh ?? (i === 0 ? chapter[0]?.kinds : undefined)
        return (
          <section key={title} class={`chapter chapter-${i + 1}`}>
            <h2><small>Chapitre {i + 1}</small>{title}</h2>
            <p>{text}</p>
            {fresh && <ul class="chips" aria-label="Nouveaux modules">{fresh.map((k) => <li key={k}>{kindName[k]}</li>)}</ul>}
            <div class="levels">
              {chapter.map((l) => (
                <button key={l.id} type="button" aria-pressed={l.id === current} onClick={() => choose(l.id)}>
                  <b>{l.id}</b>
                  <Stars count={done[l.id] ?? 0} />
                  <span>{levelText(l).join('\n')}</span>
                </button>
              ))}
            </div>
          </section>
        )
      })}
    </>
  )
}

function Daily({ level }: { level?: Level }) {
  if (!level?.date) return null
  const played = daily(level.date)
  return (
    <section class="chapter chapter-4">
      <h2><small>Bombe du jour</small>{dayText(level.date)}</h2>
      <p>La même pour tout le monde, jusqu’à minuit (heure UTC). Désamorcez-la, puis envoyez votre temps aux autres.</p>
      <p><b>{levelText(level).join(', ')}</b></p>
      {played && <p>Votre premier essai : <b>{dailyScore(played)}</b>.</p>}
      <BigButton tone="yellow" onClick={() => choose('daily')}>{played ? 'La refaire' : 'Relever le défi'}</BigButton>
    </section>
  )
}

export const dailyScore = ({ won, seconds, strikes }: { won: boolean; seconds: number; strikes: number }) =>
  won ? `désamorcée en ${Math.floor(seconds / 60)} min ${String(seconds % 60).padStart(2, '0')}, ${plural(strikes, 'erreur')}` : 'elle a explosé'

/** The baskets are what is new in the first chapters. */
function basketsOf(levels: Level[]) {
  const find = (id: string) => levels.find((l) => l.id === id)
  return [['Simples', find('1-1')?.kinds ?? []], ['Moyens', find('2-1')?.fresh ?? []], ['Durs', find('3-1')?.fresh ?? []]] as const
}

function Custom({ levels, from }: { levels: Level[]; from?: Level }) {
  const baskets = basketsOf(levels)
  const [level, setLevel] = useState<Level>(from ?? { id: 'custom', modules: 4, seconds: 360, glitches: 0, hurry: false, split: false, kinds: baskets.flatMap(([, kinds]) => kinds) })
  const set = (change: Partial<Level>) => setLevel({ ...level, ...change })
  const toggle = (k: Kind) => set({ kinds: level.kinds.includes(k) ? level.kinds.filter((o) => o !== k) : [...level.kinds, k] })
  return (
    <section class="chapter custom">
      <Stepper label="Modules" value={level.modules} min={1} max={6} onChange={(modules) => set({ modules })} />
      <Stepper label="Minutes" value={level.seconds / 60} min={1} max={15} onChange={(minutes) => set({ seconds: minutes * 60 })} />
      <Stepper label="Pannes" value={level.glitches} min={0} max={4} onChange={(glitches) => set({ glitches })} />
      <Switch label="Le chrono accélère à chaque erreur" on={level.hurry} onChange={(hurry) => set({ hurry })} />
      <Switch label="Pages du manuel coupées en deux (dès 2 experts)" on={level.split} onChange={(split) => set({ split })} />
      {baskets.map(([name, kinds]) => (
        <fieldset key={name}>
          <legend>{name}</legend>
          <div class="chips">{kinds.map((k) => <button key={k} type="button" aria-pressed={level.kinds.includes(k)} onClick={() => toggle(k)}>{kindName[k]}</button>)}</div>
        </fieldset>
      ))}
      <BigButton disabled={level.kinds.length === 0} onClick={() => choose('custom', level)}>Valider</BigButton>
    </section>
  )
}

type StepperProps = { label: string; value: number; min: number; max: number; onChange: (value: number) => void }

const Stepper = ({ label, value, min, max, onChange }: StepperProps) => (
  <div class="stepper" role="group" aria-label={label}>
    <span>{label}</span>
    <IconButton icon="minus" label="Moins" class="dark" disabled={value <= min} onClick={() => onChange(value - 1)} />
    <output>{value}</output>
    <IconButton icon="plus" label="Plus" class="dark" disabled={value >= max} onClick={() => onChange(value + 1)} />
  </div>
)

const Switch = ({ label, on, onChange }: { label: string; on: boolean; onChange: (on: boolean) => void }) => (
  <label class="switch"><input type="checkbox" checked={on} onChange={() => onChange(!on)} />{label}</label>
)
