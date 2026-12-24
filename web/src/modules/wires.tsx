import type { WireColor, WireRule } from '../net/protocol'
import { capitalized, colorName, edgeText, ordinal, plural } from '../text'
import type { ModuleUI } from './registry'
import { Choice, ReadDown, Rules, Title } from './page'

const HEX: Record<WireColor, string> = { red: '#d92b26', white: '#fff', blue: '#2b62f0', yellow: '#f2b400', black: '#1b1b22' }
// Black wires get a light outline, all others a dark one.
const outline = (c: WireColor) => (c === 'black' ? '#8a8a96' : '#1b1b22')

function Cable({ d, color, width }: { d: string; color: WireColor; width: number }) {
  return (
    <g fill="none">
      <path d={d} stroke={outline(color)} stroke-width={width * 1.38} />
      <path d={d} stroke={HEX[color]} stroke-width={width} />
    </g>
  )
}

const WHOLE = 'M40 40C110 8 200 72 282 40'
const CUT = 'M40 40C74 26 100 24 125 47M282 40C240 56 214 50 194 25'

const testText = {
  none: (color: string) => `aucun fil ${color}`,
  many: (color: string) => `plusieurs fils ${color}s`,
  first: (color: string) => `le premier est ${color}`,
  last: (color: string) => `le dernier est ${color}`,
}

function condition({ test, color, also, alsoColor, edge }: WireRule): string {
  if (test === 'else') return 'Sinon'
  const parts = [testText[test](colorName[color!])]
  if (also) parts.push(testText[also](colorName[alsoColor!]))
  if (edge) parts.push(edgeText[edge])
  return `${capitalized(parts.join(' et '))} ?`
}

const cutText = ({ cut, cutColor }: WireRule) =>
  cut > 0 ? `Coupe le ${ordinal(cut)}` : cutColor ? `Coupe le dernier ${colorName[cutColor]}` : 'Coupe le dernier'

/** Shows one condition. Lists with double ones do without. */
function RuleIcon({ rule }: { rule: WireRule }) {
  const lit = { none: [], many: [0, 2], first: [0], last: [2], else: [] }[rule.test] as number[]
  return (
    <svg class="rule-icon" viewBox="0 0 64 52" aria-hidden="true">
      {[0, 1, 2].map((i) => {
        const color = lit.includes(i) ? rule.color! : null
        return (
          <g key={i} stroke-linecap="round">
            <path d={`M6 ${8 + i * 18}h52`} stroke={color ? outline(color) : '#1b1b22'} stroke-width="10" />
            <path d={`M6 ${8 + i * 18}h52`} stroke={color ? HEX[color] : '#c9c6bc'} stroke-width="6" />
          </g>
        )
      })}
      {rule.test === 'none' && <path d="M14 46 50 6" stroke={HEX[rule.color!]} stroke-width="8" stroke-linecap="round" />}
    </svg>
  )
}

export const wires: ModuleUI<'wires'> = {
  hint: 'Un seul fil est le bon. Décris-les tous.',

  Mini: ({ view }) => (
    <svg viewBox="30 0 262 200" aria-hidden="true">
      {view.colors.map((c, i) => (
        <g key={i} transform={`translate(0 ${(i + 0.5) * (200 / view.colors.length) - 40})`}>
          <Cable d={view.cut[i] ? CUT : WHOLE} color={c} width={13} />
        </g>
      ))}
    </svg>
  ),

  Panel: ({ view, act }) => (
    <div class="wires-panel">
      {view.colors.map((c, i) => (
        <button key={i} type="button" disabled={view.cut[i]} onClick={() => act({ wire: i })} aria-label={`Couper le fil ${i + 1}, ${colorName[c]}`}>
          <svg viewBox="0 0 322 80" aria-hidden="true">
            <Cable d={view.cut[i] ? CUT : WHOLE} color={c} width={16} />
            <rect y="22" width="46" height="36" rx="8" />
            <rect x="276" y="22" width="46" height="36" rx="8" />
            <text x="23" y="46">{i + 1}</text>
          </svg>
        </button>
      ))}
    </div>
  ),

  Page: ({ page }) => (
    <>
      <Title>Combien de fils ?</Title>
      <Choice items={Object.entries(page)} name={([count]) => plural(Number(count), 'fil')} label="Nombre de fils" class="picker">
        {([, rules]) => (
          <>
            <ReadDown />
            <Rules lines={rules.map((rule) => ({ icon: rules.some((r) => r.also) ? null : <RuleIcon rule={rule} />, when: condition(rule), then: cutText(rule) }))} />
          </>
        )}
      </Choice>
    </>
  ),

  explain: ({ wire, color }) => `Il fallait couper le ${ordinal(wire + 1)} fil, le ${colorName[color]}.`,
}
