import { useRef, useState } from 'preact/hooks'
import type { Modules } from '../net/protocol'
import { directionText } from '../text'
import { IconButton, Rounds } from '../ui/bits'
import { GlyphIcon } from '../ui/GlyphIcon'
import type { ModuleUI } from './registry'

type PanelProps = { view: Modules['safe']['view']; act: (action: Modules['safe']['action']) => void }

const Ticks = ({ numbers }: { numbers: number }) => (
  <>
    {Array.from({ length: numbers }, (_, n) => (
      <g key={n} transform={`rotate(${(n * 360) / numbers})`}><path d="M0-98v12" /><text y="-64">{n}</text></g>
    ))}
  </>
)

/**
 * Turning is local: the server only hears about the number that is confirmed,
 * and on which side the dial has been turned to reach it.
 */
function Dial({ view, act }: PanelProps) {
  const step = 360 / view.numbers
  const dial = useRef<SVGSVGElement>(null)
  const grab = useRef<number | null>(null)
  const turned = useRef(0) // degrees since the last confirmed number, clockwise
  const [clicks, setClicks] = useState(0)
  const number = (((view.at - clicks) % view.numbers) + view.numbers) % view.numbers

  function draw(degrees: number) {
    turned.current = degrees
    dial.current!.style.setProperty('--turn', `${degrees - view.at * step}deg`)
    setClicks(Math.round(degrees / step))
  }
  function angle(e: PointerEvent) {
    const box = dial.current!.getBoundingClientRect()
    return (Math.atan2(e.clientY - box.top - box.height / 2, e.clientX - box.left - box.width / 2) * 180) / Math.PI
  }
  function onPointerDown(e: PointerEvent) {
    dial.current!.setPointerCapture(e.pointerId)
    grab.current = angle(e)
  }
  function onPointerMove(e: PointerEvent) {
    if (grab.current === null) return
    const now = angle(e)
    const change = ((now - grab.current + 540) % 360) - 180 // the short way around
    grab.current = now
    draw(turned.current + change)
  }
  function onPointerUp() {
    grab.current = null
    draw(Math.round(turned.current / step) * step)
  }

  return (
    <>
      <div class="dial">
        <svg ref={dial} viewBox="-116 -120 232 236" style={{ '--turn': `${-view.at * step}deg` }} role="img" aria-label={`Molette sur ${number}`}
          onPointerDown={onPointerDown} onPointerMove={onPointerMove} onPointerUp={onPointerUp} onPointerCancel={onPointerUp}>
          <circle r="112" class="rim" />
          <g class="ticks"><circle r="102" class="plate-metal" /><Ticks numbers={view.numbers} /></g>
          <circle r="42" class="hub" />
          <text class="now" y="14">{number}</text>
          <path class="pointer" d="M-11-119h22L0-97z" />
        </svg>
      </div>
      <div class="dial-keys">
        <IconButton icon="left" label="Un cran à gauche" onClick={() => draw((clicks - 1) * step)} />
        <button type="button" class="plain dark" disabled={clicks === 0} onClick={() => act({ turn: clicks < 0 ? 'left' : 'right', number })}>
          {clicks === 0 ? 'Tourne la molette' : `Valider : ${number} ${directionText[clicks < 0 ? 'left' : 'right']}`}
        </button>
        <IconButton icon="right" label="Un cran à droite" onClick={() => draw((clicks + 1) * step)} />
      </div>
    </>
  )
}

export const safe: ModuleUI<'safe'> = {
  hint: 'Tourne la molette avec le doigt, dans le bon sens, puis valide.',

  Mini: ({ view }) => (
    <span class="mini-safe">
      <GlyphIcon name={view.glyph} />
      <svg viewBox="-116 -120 232 236" aria-hidden="true">
        <circle r="112" class="rim" /><circle r="102" class="plate-metal" /><g class="ticks"><Ticks numbers={view.numbers} /></g><circle r="42" class="hub" /><path class="pointer" d="M-11-119h22L0-97z" />
      </svg>
    </span>
  ),

  Panel: ({ view, act }) => (
    <div class="safe-panel">
      <div class="safe-top"><span>Gravé dessus :</span><GlyphIcon name={view.glyph} /><Rounds done={view.done} total={view.rounds} /></div>
      {/* A new dial for each number, which starts where the last one stopped. */}
      <Dial key={view.done} view={view} act={act} />
    </div>
  ),

  Page: ({ page }) => {
    const [even, odd] = page.leftIfEven ? ['gauche, droite, gauche', 'droite, gauche, droite'] : ['droite, gauche, droite', 'gauche, droite, gauche']
    return (
      <>
        <h2>Ouvrir le coffre</h2>
        <p>Demande le dessin gravé : sa ligne donne les trois numéros. Le sens change à chaque numéro :</p>
        <ul class="order">
          <li>numéro de série pair : <b>{even}</b></li>
          <li>numéro de série impair : <b>{odd}</b></li>
        </ul>
        <ul class="combinations">
          {page.rows.map((row) => <li key={row.glyph}><GlyphIcon name={row.glyph} />{row.numbers.map((n, i) => <b key={i}>{n}</b>)}</li>)}
        </ul>
      </>
    )
  },

  explain: ({ turn, number }) => `Il fallait tourner la molette ${directionText[turn]}, jusqu’au ${number}.`,
}
