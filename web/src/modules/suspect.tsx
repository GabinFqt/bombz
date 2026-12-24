import { CodePad } from '../ui/CodePad'
import { describe, Monster } from '../ui/Monster'
import { Advice, Title } from './page'
import type { ModuleUI } from './registry'

export const suspect: ModuleUI<'suspect'> = {
  hint: 'Décris-le bien : ils sont nombreux à se ressembler.',

  Mini: ({ view }) => <Monster {...view} />,

  Panel: ({ view, act }) => (
    <div class="suspect-panel">
      <div class="portrait" role="img" aria-label={`Un monstre avec ${describe(view.face)}`}><Monster {...view} /></div>
      <CodePad length={3} label="C’est ce monstre !" onSubmit={(code) => act({ code })} />
    </div>
  ),

  Page: ({ page }) => (
    <>
      <Title>Les suspects</Title>
      <Advice>Trouve qui est sur la bombe et donne son code. C’est une photocopie : la couleur ne t’aidera pas.</Advice>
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
