import type { ComponentChildren, JSX } from 'preact'
import { useLayoutEffect, useState } from 'preact/hooks'
import { modules } from '../modules/registry'
import type { Edgework, Slot, Status } from '../net/protocol'
import { angry, openModule } from '../store'
import { kindName } from '../text'
import { Eyes, IconButton } from '../ui/bits'
import { Timer } from '../ui/Timer'
import { useSpin } from './useSpin'

type Size = { w: number; h: number; d: number }
const TALL: Size = { w: 282, h: 424, d: 122 }
const WIDE: Size = { w: 560, h: 400, d: 180 }
const HANDLE = 80
// Room around the bomb, so that no corner leaves the scene while it turns.
const MARGIN = { tall: 1.14, wide: 1.36 }

/** Modules have a name, unless it would give away the page of a blind manual. */
type Props = { slots: Slot[]; edgework: Edgework; status: Status; named: boolean }

/** The bomb as a box in CSS 3D, to be turned around to find its modules. */
export function Bomb3D({ slots, edgework, status, named }: Props) {
  const { scene, turn, handlers } = useSpin()
  const [fit, setFit] = useState({ size: TALL, scale: 1 })

  useLayoutEffect(() => {
    const el = scene.current!
    const observer = new ResizeObserver(() => {
      const { clientWidth: w, clientHeight: h } = el
      const size = w > h * 1.1 && w > 640 ? WIDE : TALL
      setFit({ size, scale: Math.min(1.35, w / (size.w * 1.28), h / ((size.h + HANDLE) * (size === WIDE ? MARGIN.wide : MARGIN.tall))) })
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const { size, scale } = fit
  const { w, h, d } = size
  const wide = size === WIDE
  const front = Math.ceil((slots.length * 2) / 3)
  const plates = (from: number, to: number) => {
    const columns = wide || to - from > 2 ? 2 : 1
    return (
      <div class="plates" style={{ gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))` }}>
        {slots.slice(from, to).map((slot, i) => <Plate key={from + i} slot={slot} index={from + i} named={named} />)}
      </div>
    )
  }

  return (
    <div class="bomb-area">
      <div class="scene" ref={scene} {...handlers}>
        <div class="floor" style={{ width: `${w * scale * 1.15}px` }} />
        <div class="fit" style={{ transform: `translateY(${(HANDLE / 2) * scale}px) scale(${scale})` }}>
          <div class="box">
            <Core {...size} />
            <Handle h={h} />
            <svg class="watcher" viewBox="-55 -30 110 60" style={{ marginTop: `${-h / 2 - 50}px` }} aria-hidden="true">
              <g transform="scale(1.15)"><Eyes mood={angry.value ? 'angry' : 'side'} /></g>
            </svg>
            <Side w={w} h={h} at={`translateZ(${d / 2}px)`} class="front">
              <Timer status={status} ticking />
              {plates(0, front)}
            </Side>
            <Side w={w} h={h} at={`rotateY(180deg) translateZ(${d / 2}px)`} class="rear">
              <p class="note">{front < slots.length ? 'Tu croyais avoir fini ?' : 'Circulez, y a rien à voir.'}</p>
              {plates(front, slots.length)}
            </Side>
            <Side w={d} h={h} at={`rotateY(90deg) translateZ(${w / 2}px)`} class="flank"><Batteries w={d} h={h} count={edgework.batteries} /></Side>
            <Side w={d} h={h} at={`rotateY(-90deg) translateZ(${w / 2}px)`} class="flank"><Serial w={d} h={h} edgework={edgework} /></Side>
            <Side w={w} h={d} at={`rotateX(90deg) translateZ(${h / 2}px)`} class="top" />
            <Side w={w} h={d} at={`rotateX(-90deg) translateZ(${h / 2}px)`} class="under"><span>Ne pas secouer</span></Side>
          </div>
        </div>
      </div>
      <div class="turners">
        <IconButton icon="left" label="Tourner vers la gauche" onClick={() => turn(90)} />
        <button type="button" class="plain dark" onClick={() => turn(180)}>Voir derrière</button>
        <IconButton icon="right" label="Tourner vers la droite" onClick={() => turn(-90)} />
      </div>
    </div>
  )
}

const centered = (w: number, h: number, transform: string) => ({ width: `${w}px`, height: `${h}px`, margin: `${-h / 2}px 0 0 ${-w / 2}px`, transform })

type SideProps = { w: number; h: number; at: string; class: string; children?: ComponentChildren }
const Side = ({ w, h, at, class: name, children }: SideProps) => <div class={`side ${name}`} style={centered(w, h, at)}>{children}</div>

/** A darker box just inside, seen through the rounded corners of the sides. */
function Core({ w, h, d }: Size) {
  const [x, y, z] = [w - 6, h - 6, d - 6]
  const sides: [number, number, string][] = [
    [x, y, `translateZ(${z / 2}px)`],
    [x, y, `rotateY(180deg) translateZ(${z / 2}px)`],
    [z, y, `rotateY(90deg) translateZ(${x / 2}px)`],
    [z, y, `rotateY(-90deg) translateZ(${x / 2}px)`],
    [x, z, `rotateX(90deg) translateZ(${y / 2}px)`],
    [x, z, `rotateX(-90deg) translateZ(${y / 2}px)`],
  ]
  return <>{sides.map(([a, b, at]) => <Side key={at} w={a} h={b} at={at} class="core" />)}</>
}

/** Stacked slices give the round handle its thickness; flat strips close it. */
const Handle = ({ h }: { h: number }) => (
  <div class="handle" style={{ transform: `translateY(${-h / 2}px)` }} aria-hidden="true">
    {[-10, -6, -2, 2, 6, 10].map((z) => (
      <svg key={z} viewBox="0 0 150 74" style={{ transform: `translateZ(${z}px)` }}>
        <path d="M14 74V30a18 18 0 0 1 18-18h86a18 18 0 0 1 18 18v44" class={Math.abs(z) === 10 ? 'edge' : ''} />
      </svg>
    ))}
    {[-69, -53, 53, 69].map((x) => <i key={x} class="post" style={{ transform: `translateX(${x}px) rotateY(90deg)` }} />)}
    {[-46, 46].map((x) => <i key={x} class="post cap" style={{ transform: `translateX(${x}px) rotateY(90deg)` }} />)}
    <i class="crossbar" />
  </div>
)

function Plate({ slot, index, named }: { slot: Slot; index: number; named: boolean }) {
  const Mini = modules[slot.kind].Mini as (props: { view: unknown }) => JSX.Element
  const name = named ? kindName[slot.kind] : `numéro ${index + 1}`
  return (
    <button
      type="button"
      class={`plate ${slot.solved ? 'solved' : ''}`}
      disabled={slot.solved}
      onClick={() => openModule(index)}
      aria-label={slot.solved ? `Module ${name}, désamorcé` : `Ouvrir le module ${name}`}
    >
      <span class="plate-name">{named ? name : '???'}<i class="led" /></span>
      <Mini view={slot.view} />
    </button>
  )
}

const BATTERY_STEP = 108

function Batteries({ w, h, count }: { w: number; h: number; count: number }) {
  const scale = Math.min(1, (h - 60) / (4 * BATTERY_STEP))
  const top = (h - (count * BATTERY_STEP - 8) * scale) / 2
  return (
    <svg viewBox={`0 0 ${w} ${h}`} role="img" aria-label={`Piles : ${count}`}>
      <rect class="hole" x="12" y="20" width={w - 24} height={h - 40} rx="16" />
      {count === 0 && <text x={w / 2} y={h / 2} class="empty">Vide</text>}
      {Array.from({ length: count }, (_, i) => (
        <g key={i} transform={`translate(${w / 2} ${top + i * BATTERY_STEP * scale}) scale(${scale})`}>
          <rect x="-12" y="0" width="24" height="12" rx="3" fill="#e9e9ee" />
          <rect x="-30" y="8" width="60" height="92" rx="9" fill="#2b62f0" />
          <path d="M-30 36V17a9 9 0 0 1 9-9h42a9 9 0 0 1 9 9v19z" fill="#ffc400" />
          <rect x="-22" y="14" width="8" height="80" rx="4" fill="#fff" opacity=".45" />
          <path d="M0 46v20M-10 56h20M-10 82h20" stroke="#fff" stroke-width="6" stroke-linecap="round" />
        </g>
      ))}
    </svg>
  )
}

function Serial({ w, h, edgework }: { w: number; h: number; edgework: Edgework }) {
  return (
    <svg viewBox={`0 0 ${w} ${h}`} role="img" aria-label={`Numéro de série ${edgework.serial}, voyant ${edgework.light ? 'allumé' : 'éteint'}`}>
      <g transform={`translate(${w / 2} ${h / 2}) rotate(90)`}>
        <rect x={-h / 2 + 24} y="-34" width={h * 0.6} height="68" rx="10" fill="#fff" />
        <text x={-h / 2 + 38} y="-15" class="caption">N° de série</text>
        <text x={-h / 2 + 38} y="27" class="serial">{edgework.serial}</text>
        <g transform={`translate(${h / 2 - 66})`} class={`lamp ${edgework.light ? 'on' : ''}`}>
          {edgework.light && <path d="M0-40V-33M0 40V33M-40 0H-33M40 0H33M-28-28l5 5M28 28l-5-5M28-28l-5 5M-28 28l5-5" />}
          <circle r="28" class="socket" />
          <circle r="19" class="bulb" />
        </g>
      </g>
    </svg>
  )
}
