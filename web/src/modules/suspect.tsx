import { CodePad } from '../ui/CodePad'
import { describe, Monster } from '../ui/Monster'
import type { ModuleUI } from './registry'

export const suspect: ModuleUI<'suspect'> = {
  hint: 'Décris-le bien : ils sont douze à se ressembler.',

  Mini: ({ view }) => <Monster {...view} />,

  Panel: ({ view, act }) => (
    <div class="suspect-panel">
      <div class="portrait" role="img" aria-label={`Un monstre avec ${describe(view.face)}`}><Monster {...view} /></div>
      <CodePad length={3} label="C’est ce monstre !" onSubmit={(code) => act({ code })} />
    </div>
  ),

  Page: ({ page }) => (
    <>
      <h2>Les suspects</h2>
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
