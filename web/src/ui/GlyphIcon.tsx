import type { ComponentChildren } from 'preact'
import type { Doodle, Glyph } from '../net/protocol'

const dot = (x: number, y: number, r = 3) => <circle cx={x} cy={y} r={r} fill="currentColor" stroke="none" />

const mirrored = (drawing: ComponentChildren) => <g transform="matrix(-1 0 0 1 48 0)">{drawing}</g>
const upsideDown = (drawing: ComponentChildren) => <g transform="matrix(1 0 0 -1 0 48)">{drawing}</g>

const PLAIN: Record<Doodle, ComponentChildren> = {
  cyclops: <><circle cx="24" cy="28" r="14" />{dot(24, 28, 5)}<path d="M16 13l-3-8M24 11V3M32 13l3-8" /></>,
  spiral: <path d="M25 26c0-3 5-3 5 1s-6 7-11 4-6-13 1-17 18-1 20 8-3 19-14 20S6 38 5 28" />,
  cactus: <><path d="M24 44V12M24 32H13V20M24 26h11V15M12 44h24" />{dot(24, 6, 4)}</>,
  fish: <><path d="M6 22c8-13 22-13 28 0-6 13-20 13-28 0zM34 22l9-8v16zM16 32v11h-4M25 31v12h-4" />{dot(15, 20, 2.5)}</>,
  tongue: <path d="M6 14c4 16 32 16 36 0M19 26v11c0 7 10 7 10 0V26" />,
  fork: <path d="M10 6v10c0 9 28 9 28 0V6M24 4v40M15 44h18" />,
  ghost: <><path d="M10 42V20c0-20 28-20 28 0v22l-7-6-7 6-7-6z" />{dot(18, 21)}{dot(30, 21)}</>,
  umbrella: <path d="M5 24c4-24 34-24 38 0zM24 24v14c0 7-10 7-10 0M24 6V2" />,
  snail: <><circle cx="21" cy="25" r="11" /><path d="M21 25h4M4 40h30c8 0 9-8 7-16M41 24l-4-8M41 24l5-7" />{dot(21, 25, 3)}</>,
  crown: <><path d="M6 38h36l3-24-11 9-10-15-10 15-11-9z" />{dot(24, 30)}</>,
  mustache: <path d="M24 20c-6-8-15-4-14 5 0 5-4 6-7 3 1 12 17 13 21 0 4 13 20 12 21 0-3 3-7 2-7-3 1-9-8-13-14-5z" />,
  ufo: <><path d="M14 22c0-16 20-16 20 0M4 26c0-7 40-7 40 0s-40 7-40 0zM16 35l-4 9M32 35l4 9" />{dot(24, 27, 2.5)}</>,
}

const DRAWINGS: Record<Glyph, ComponentChildren> = {
  ...PLAIN,
  cyclops2: upsideDown(PLAIN.cyclops),
  spiral2: mirrored(PLAIN.spiral),
  cactus2: <><path d="M24 44V12M24 20H13v12M24 17h11v12M12 44h24" />{dot(24, 6, 4)}</>,
  fish2: <><path d="M6 25c8-13 22-13 28 0-6 13-20 13-28 0zM34 25l9-8v16zM14 14l5-8 6 9" />{dot(15, 23, 2.5)}</>,
  tongue2: <path d="M6 26C10 10 38 10 42 26M19 15v15c0 7 10 7 10 0V15" />,
  fork2: upsideDown(PLAIN.fork),
  ghost2: <>{PLAIN.ghost}<circle cx="24" cy="31" r="3" /></>,
  umbrella2: mirrored(PLAIN.umbrella),
  snail2: mirrored(PLAIN.snail),
  crown2: <><path d="M6 40h36l3-22-11 8-10-13-10 13-11-8z" />{dot(3, 13)}{dot(24, 8)}{dot(45, 13)}</>,
  mustache2: upsideDown(PLAIN.mustache),
  ufo2: <>{PLAIN.ufo}<path d="M24 10V3M20 3h8" /></>,
}

/** What each doodle might be called, for screen readers and explanations. */
export const glyphName: Record<Glyph, string> = {
  cyclops: 'œil à trois cils', spiral: 'spirale', cactus: 'cactus', fish: 'poisson à pattes', tongue: 'langue tirée',
  fork: 'fourche', ghost: 'fantôme', umbrella: 'parapluie', snail: 'escargot', crown: 'couronne', mustache: 'moustache', ufo: 'soucoupe',
  cyclops2: 'œil aux cils vers le bas', spiral2: 'spirale à l’envers', cactus2: 'cactus aux bras baissés', fish2: 'poisson sans pattes',
  tongue2: 'langue tirée et bouche triste', fork2: 'fourche à l’envers', ghost2: 'fantôme bouche ouverte', umbrella2: 'parapluie au manche tourné à droite',
  snail2: 'escargot qui va à gauche', crown2: 'couronne à trois boules', mustache2: 'moustache tombante', ufo2: 'soucoupe avec une antenne',
}

/** The place is only needed inside another drawing. */
type GlyphIconProps = { name: Glyph; x?: number; y?: number; width?: number; height?: number }

export const GlyphIcon = ({ name, ...place }: GlyphIconProps) => (
  <svg {...place} class="glyph" viewBox="0 0 48 48" role="img" aria-label={glyphName[name]}>
    {DRAWINGS[name]}
  </svg>
)
