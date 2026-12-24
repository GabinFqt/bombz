import { useLayoutEffect, useRef } from 'preact/hooks'

// Kept between mounts: the bomb is where it was left after closing a module.
let rx = -14
let ry = -26

export function resetSpin() {
  rx = -14
  ry = -26
}

const DRAG_START_PX = 7
const SNAP_DEG = 24
const TILT_LIMIT = 38

/**
 * Lets a finger or a mouse turn the bomb. It writes CSS variables on the scene
 * and nothing else: no render, no loop, no work at all while the bomb is still.
 */
export function useSpin() {
  const scene = useRef<HTMLDivElement>(null)
  const grab = useRef<{ x: number; y: number; rx: number; ry: number; moving: boolean } | null>(null)

  function draw(dragging = false) {
    const el = scene.current
    if (!el) return
    el.classList.toggle('dragging', dragging)
    el.style.setProperty('--rx', `${rx}deg`)
    el.style.setProperty('--ry', `${ry}deg`)
    el.style.setProperty('--shadow', String(0.55 + 0.45 * Math.abs(Math.cos((ry * Math.PI) / 180))))
  }
  // Before the first paint, or the bomb would swing from its default angle.
  useLayoutEffect(() => draw(), [])

  function turn(degrees: number) {
    rx = -12
    ry = Math.round(ry / 90) * 90 + degrees
    draw()
  }

  function onPointerDown(e: PointerEvent) {
    if (e.isPrimary) grab.current = { x: e.clientX, y: e.clientY, rx, ry, moving: false }
  }

  function onPointerMove(e: PointerEvent) {
    const g = grab.current
    if (!g || !e.isPrimary) return
    const dx = e.clientX - g.x
    const dy = e.clientY - g.y
    if (!g.moving) {
      if (Math.hypot(dx, dy) < DRAG_START_PX) return
      g.moving = true
      // From now on the click goes to the scene, so no module opens by mistake.
      scene.current?.setPointerCapture(e.pointerId)
    }
    ry = g.ry + dx * 0.55
    rx = Math.max(-TILT_LIMIT, Math.min(TILT_LIMIT, g.rx - dy * 0.4))
    draw(true)
  }

  function onPointerUp(e: PointerEvent) {
    if (!e.isPrimary) return
    const moved = grab.current?.moving
    grab.current = null
    if (!moved) return
    const face = Math.round(ry / 90) * 90
    if (Math.abs(face - ry) < SNAP_DEG) ry = face
    draw()
  }

  return { scene, turn, handlers: { onPointerDown, onPointerMove, onPointerUp, onPointerCancel: onPointerUp } }
}
