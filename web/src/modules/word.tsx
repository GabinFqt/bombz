import { useState } from 'preact/hooks'
import { IconButton } from '../ui/bits'
import type { ModuleUI } from './registry'

// Wheels stay where they were left when the module is closed and opened again.
const positions = new Map<string, number[]>()

export const word: ModuleUI<'word'> = {
  hint: 'Un seul mot du manuel peut s’écrire avec ces lettres.',

  Mini: ({ view }) => (
    <span class="mini-word">
      {view.wheels.map((wheel, i) => <i key={i}>{wheel[positions.get(view.wheels.join())?.[i] ?? 0]}</i>)}
    </span>
  ),

  Panel: ({ view, act }) => {
    const key = view.wheels.join()
    const [at, setAt] = useState(positions.get(key) ?? view.wheels.map(() => 0))
    const letter = (i: number, shift = 0) => {
      const wheel = view.wheels[i]!
      return wheel[(at[i]! + shift + wheel.length) % wheel.length]
    }
    const roll = (i: number, step: number) => {
      const next = at.map((p, j) => (j === i ? (p + step + view.wheels[i]!.length) % view.wheels[i]!.length : p))
      positions.set(key, next)
      setAt(next)
    }
    return (
      <div class="word-panel">
        <div class="wheels">
          {view.wheels.map((_, i) => (
            <div key={i} class="wheel">
              <IconButton icon="up" label={`Lettre précédente, roue ${i + 1}`} onClick={() => roll(i, -1)} />
              <span aria-hidden="true">{letter(i, -1)}</span>
              <b aria-live="polite">{letter(i)}</b>
              <span aria-hidden="true">{letter(i, 1)}</span>
              <IconButton icon="down" label={`Lettre suivante, roue ${i + 1}`} onClick={() => roll(i, 1)} />
            </div>
          ))}
        </div>
        <button type="button" class="plain dark" onClick={() => act({ word: view.wheels.map((_, i) => letter(i)).join('') })}>Valider le mot</button>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Le mot secret</h2>
      <p>Chaque roue a cinq lettres. Demande-les, puis cherche le seul mot possible.</p>
      <ul class="words">{page.words.map((w) => <li key={w}>{w}</li>)}</ul>
    </>
  ),

  explain: ({ word: answer }) => `Le mot secret était ${answer}.`,
}
