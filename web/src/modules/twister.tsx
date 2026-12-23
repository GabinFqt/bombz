import { useState } from 'preact/hooks'
import type { Modules } from '../net/protocol'
import { Rounds } from '../ui/bits'
import type { ModuleUI } from './registry'

type PanelProps = { view: Modules['twister']['view']; act: (action: Modules['twister']['action']) => void }

const isKey = (e: KeyboardEvent) => e.key === ' ' || e.key === 'Enter'

/** Everything is hidden as soon as the finger leaves the pad. */
function Reader({ view, act }: PanelProps) {
  const [held, setHeld] = useState(false)
  const choose = (word?: string) => word && act({ round: view.done, word })
  // Slide to a word and let go of it, or tap it with another finger.
  function release(e: PointerEvent) {
    setHeld(false)
    const under = document.elementFromPoint(e.clientX, e.clientY)?.closest<HTMLElement>('[data-word]')
    choose(under?.dataset.word)
  }
  function onKeyDown(e: KeyboardEvent) {
    if (isKey(e)) setHeld(true)
    else if (held) choose(view.choices[Number(e.key) - 1])
  }
  return (
    <>
      <p class="phrase">{held ? view.text.replace('…', '_____') : 'Chut ! La phrase est cachée.'}</p>
      <div class="mixup-keys">
        {view.choices.map((word) => (
          <button key={word} type="button" tabIndex={-1} data-word={word} disabled={!held} onPointerDown={() => held && choose(word)}>{held ? word : '•••'}</button>
        ))}
      </div>
      <button type="button" class={`hold-pad ${held ? 'held' : ''}`}
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId)
          setHeld(true)
        }}
        onPointerUp={release}
        onPointerCancel={() => setHeld(false)}
        onKeyDown={onKeyDown}
        onKeyUp={(e) => isKey(e) && setHeld(false)}
        onBlur={() => setHeld(false)}
        onContextMenu={(e) => e.preventDefault()}
      >{held ? 'Ne lâche pas !' : 'Garde le doigt ici'}</button>
    </>
  )
}

const Lips = () => (
  <svg class="lips" viewBox="0 0 100 60" aria-hidden="true"><path d="M6 28C26 4 40 4 50 12 60 4 74 4 94 28 74 64 26 64 6 28z" fill="#d92b26" /><path d="M6 28c24 6 64 6 88 0" /></svg>
)

export const twister: ModuleUI<'twister'> = {
  hint: 'Lis la phrase à voix haute, puis glisse le doigt sur le bon mot. Sans rire !',

  Mini: () => <Lips />,

  Panel: ({ view, act }) => (
    <div class="twister-panel">
      <Rounds done={view.done} total={view.rounds} />
      <Reader view={view} act={act} />
    </div>
  ),

  Page: ({ page }) => (
    <>
      <h2>Ne ris pas</h2>
      <p>Le démineur lit une phrase à trou. Trouve-la et relis-la <b>en entier et à voix haute</b> : il manque le mot en gras.</p>
      <ul class="bulletin">
        {page.phrases.map((p) => {
          const [before, after] = p.text.split('…')
          return <li key={p.text}><span>{before}<b>{p.word}</b>{after}.</span></li>
        })}
      </ul>
    </>
  ),

  explain: ({ text, word }) => `La phrase était : « ${text.replace('…', word)} ».`,
}
