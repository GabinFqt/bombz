// What the pages of the manual are made of.
import { createContext, type ComponentChildren } from 'preact'
import { useContext, useState } from 'preact/hooks'
import type { ManualStyle, Note } from '../net/protocol'
import { capitalized, edgeText } from '../text'

/** How much the manual helps its readers. */
export const Style = createContext<ManualStyle>('guided')

/** The name of a page gives it away: experts have to do without in a blind manual. */
export const Title = ({ children }: { children: ComponentChildren }) => (useContext(Style) === 'blind' ? null : <h2>{children}</h2>)

/** Tells what to ask, and how to go about it. Others only get the bare rule, if there is one. */
export const Advice = ({ rule, children }: { rule?: ComponentChildren; children: ComponentChildren }) => {
  const text = useContext(Style) === 'guided' ? children : rule
  return text ? <p>{text}</p> : null
}

export type RuleLine = { icon?: ComponentChildren; when: string; then: ComponentChildren }

/** Rules to read from top to bottom, where the first true one wins. */
export const Rules = ({ lines }: { lines: RuleLine[] }) => (
  <ol class="rules">
    {lines.map(({ icon, when, then }, i) => (
      <li key={i}>
        {icon}
        <span>{when}<b>{then}</b></span>
      </li>
    ))}
  </ol>
)

export const ReadDown = () => <Advice rule="La première ligne vraie l’emporte.">Lis de haut en bas et arrête-toi à la première ligne vraie.</Advice>

type ChoiceProps<T> = {
  items: T[]
  name: (item: T) => string
  label: string
  /** The layout of the buttons. */
  class?: string
  /** What to say until something is picked. Without it, the first one is. */
  prompt?: string
  children: (item: T) => ComponentChildren
}

/** Shows what goes with one item among several. A blind manual spreads them all out. */
export function Choice<T>({ items, name, label, class: layout = 'said', prompt, children }: ChoiceProps<T>) {
  const blind = useContext(Style) === 'blind'
  const [at, setAt] = useState<number | null>(prompt ? null : 0)
  if (blind) return <div class="spread">{items.map((item) => <div key={name(item)}><h3>{name(item)}</h3>{children(item)}</div>)}</div>
  return (
    <>
      <div class={layout} role="group" aria-label={label}>
        {items.map((item, i) => <button key={name(item)} type="button" aria-pressed={i === at} onClick={() => setAt(i)}>{name(item)}</button>)}
      </div>
      {at === null ? <Advice rule={label}>{prompt}</Advice> : children(items[at]!)}
    </>
  )
}

/** Exceptions, each with what it depends on. */
export const Notes = ({ notes, word }: { notes: Note[]; word: (note: Note) => string }) => (
  <ul class="notes">{notes.map((n) => <li key={n.edge}><b>{capitalized(edgeText[n.edge])}</b>{capitalized(word(n))}</li>)}</ul>
)
