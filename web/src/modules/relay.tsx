import { useState } from 'preact/hooks'
import type { Modules } from '../net/protocol'
import { Rounds } from '../ui/bits'
import { GlyphIcon } from '../ui/GlyphIcon'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

type PanelProps = { view: Modules['relay']['view']; act: (action: Modules['relay']['action']) => void }

const Lever = ({ up }: { up: boolean }) => (
  <svg class={`lever ${up ? 'up' : ''}`} viewBox="0 0 40 80" aria-hidden="true">
    <rect x="12" y="10" width="16" height="60" rx="8" />
    <circle cx="20" cy={up ? 20 : 60} r="16" />
  </svg>
)

function Levers({ view, act }: PanelProps) {
  const [up, setUp] = useState(() => Array.from({ length: view.levers }, () => false))
  return (
    <>
      <div class="levers" style={{ gridTemplateColumns: `repeat(${view.levers}, minmax(0, 1fr))` }}>
        {up.map((on, i) => (
          <button key={i} type="button" aria-pressed={on} aria-label={`Levier ${i + 1}, ${on ? 'en haut' : 'en bas'}`} onClick={() => setUp(up.map((v, j) => (i === j ? !v : v)))}>
            <Lever up={on} />
            {i + 1}
          </button>
        ))}
      </div>
      <button type="button" class="plain dark" onClick={() => act({ round: view.done, up })}>Envoyer le courant</button>
    </>
  )
}

const words = (up: boolean[]) => up.map((v) => (v ? 'haut' : 'bas')).join(', ')

export const relay: ModuleUI<'relay'> = {
  hint: 'Décris le dessin. Les experts doivent se parler pour trouver.',

  Mini: ({ view }) => (
    <span class="mini-relay" style={{ gridTemplateColumns: `1.6fr repeat(${view.levers}, 1fr)` }}>
      <GlyphIcon name={view.glyph} />
      {Array.from({ length: view.levers }, (_, i) => <Lever key={i} up={false} />)}
    </span>
  ),

  Panel: ({ view, act }) => (
    <div class="relay-panel">
      <div class="safe-top"><span>Dessin :</span><GlyphIcon name={view.glyph} /><Rounds done={view.done} total={view.rounds} /></div>
      <Levers key={view.done} view={view} act={act} />
    </div>
  ),

  Page: ({ page }) => (
    <>
      <Title>Le relais</Title>
      {page.codes && (
        <>
          <Advice>Le démineur décrit un dessin. Trouve son nom de code{page.patterns ? '.' : ' et donne-le à l’autre expert.'}</Advice>
          <ul class="codes">{page.codes.map((c) => <li key={c.glyph}><GlyphIcon name={c.glyph} /><b>{c.name}</b></li>)}</ul>
        </>
      )}
      {page.patterns && (
        <>
          <Advice>{page.codes ? 'Puis cherche ce nom de code' : 'L’autre expert te donne un nom de code. Cherche-le'} : voici les leviers, de gauche à droite.</Advice>
          <ul class="patterns">
            {page.patterns.map((p) => <li key={p.name}><b>{p.name}</b><span role="img" aria-label={words(p.up)}>{p.up.map((v, i) => <Lever key={i} up={v} />)}</span></li>)}
          </ul>
        </>
      )}
    </>
  ),

  note: (n) => (n.effect === 'invert' ? 'mets tous les leviers à l’inverse : haut devient bas.' : 'lis les leviers de droite à gauche.'),

  explain: ({ up }) => `Il fallait mettre les leviers ainsi : ${words(up)}.`,
}
