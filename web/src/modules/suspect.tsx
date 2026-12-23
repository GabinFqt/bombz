import { useState } from 'preact/hooks'
import { describe, Monster } from '../ui/Monster'
import type { ModuleUI } from './registry'

const CODE_LENGTH = 3

export const suspect: ModuleUI<'suspect'> = {
  hint: 'Décris-le bien : ils sont douze à se ressembler.',

  Mini: ({ view }) => <Monster {...view} />,

  Panel: ({ view, act }) => {
    const [code, setCode] = useState('')
    const accuse = () => {
      act({ code })
      setCode('')
    }
    return (
      <div class="suspect-panel">
        <div class="portrait" role="img" aria-label={`Un monstre avec ${describe(view.face)}`}><Monster {...view} /></div>
        <div class="code">
          <output aria-label="Code">{code.padEnd(CODE_LENGTH, '–')}</output>
          <button type="button" class="plain" disabled={!code} onClick={() => setCode('')}>Effacer</button>
        </div>
        <div class="keypad">
          {[...'1234567890'].map((n) => (
            <button key={n} type="button" disabled={code.length === CODE_LENGTH} onClick={() => setCode((c) => c + n)}>{n}</button>
          ))}
        </div>
        <button type="button" class="plain dark" disabled={code.length < CODE_LENGTH} onClick={accuse}>C’est ce monstre !</button>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <h2>Les douze suspects</h2>
      <p>Trouve qui est sur la bombe et donne son code. C’est une photocopie : la couleur ne t’aidera pas.</p>
      <ul class="suspects">
        {page.suspects.map((s) => (
          <li key={s.code}>
            <Monster face={s.face} />
            <span>{s.name}</span>
            <b>{s.code}</b>
          </li>
        ))}
      </ul>
    </>
  ),

  explain: ({ name, code }) => `C’était ${name}, code ${code}.`,
}
