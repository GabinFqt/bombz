import type { ComponentChildren } from 'preact'
import type { MonsterColor, MonsterFace } from '../net/protocol'

const COLORS: Record<MonsterColor, string> = { green: '#4bb543', purple: '#9b5de5', orange: '#ff8c1a', pink: '#ff7ab8' }
const line = { fill: 'none', stroke: '#1b1b22', 'stroke-width': 5, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' } as const

const TOPS: Record<MonsterFace['top'], ComponentChildren> = {
  horns: <path d="M-36-28-44-62-16-42zM36-28 44-62 16-42z" {...line} fill="#fff" />,
  hat: <path d="M-20-48v-24h40v24M-32-46h64" {...line} stroke-width={7} fill="#1b1b22" />,
  hair: <path d="M-14-44-22-66M0-46v-24M14-44 22-66" {...line} stroke-width={7} />,
  antennae: <><path d="M-14-44-26-62M14-44 26-62" {...line} /><circle cx="-27" cy="-65" r="7" /><circle cx="27" cy="-65" r="7" /></>,
}
const MOUTHS: Record<MonsterFace['mouth'], ComponentChildren> = {
  smile: <path d="M-16 9Q0 27 16 9" {...line} />,
  sad: <path d="M-16 20Q0 4 16 20" {...line} />,
  teeth: <path d="M-18 8h36v13h-36zM-6 8v13M6 8v13" {...line} stroke-width={4} fill="#fff" />,
  tongue: <><path d="M-2 14v9a8 8 0 0 0 16 0V11z" fill="#d92b26" stroke="#1b1b22" stroke-width="3" /><path d="M-18 11Q0 20 18 9" {...line} /></>,
}
const SKINS: Record<MonsterFace['skin'], ComponentChildren> = {
  plain: null,
  spots: [[-33, 8], [33, 4], [-24, 33], [2, 34], [28, 29], [-34, -14]].map(([x, y]) => <circle key={`${x}`} cx={x} cy={y} r="5.5" opacity=".45" />),
  stripes: <path d="M-42 4h14M42 4H28M-42 17h14M42 17H28M-42 32h84" stroke="#1b1b22" stroke-width="6" opacity=".45" />,
}
const EYES = { 1: [0], 2: [-15, 15], 3: [-24, 0, 24] }
const EXTRAS: Record<MonsterFace['extra'], (lastEye: number) => ComponentChildren> = {
  none: () => null,
  monocle: (x) => <><circle cx={x} cy="-14" r="19" {...line} stroke-width={4} /><path d={`M${x + 14} 0Q${x + 20} 24 ${x + 6} 44`} {...line} stroke-width={3} /></>,
  scar: () => <path d="M-32-24-12-42M-31-34l8 8M-23-41l8 8" {...line} stroke-width={4} />,
  tie: () => <path d="M-7 25H7L3 32l7 15-10 9-10-9 7-15z" {...line} stroke-width={3} fill="#1b1b22" />,
}

/** Without a color, the monster looks like a photocopy. */
export function Monster({ face, color }: { face: MonsterFace; color?: MonsterColor }) {
  const r = face.eyes === 1 ? 16 : face.eyes === 2 ? 13 : 10
  return (
    <svg class="monster" viewBox="-52 -78 104 134" aria-hidden="true">
      {TOPS[face.top]}
      <path d="M-44 50V-6C-44-60 44-60 44-6V50l-11-9-11 9-11-9-11 9-11-9-11 9-11-9z" {...line} fill={color ? COLORS[color] : '#e4e4e4'} />
      {SKINS[face.skin]}
      {EYES[face.eyes].map((x) => (
        <g key={x} transform={`translate(${x} -14)`}><circle r={r} {...line} stroke-width={3} fill="#fff" /><circle cx="2" r={r * 0.45} /></g>
      ))}
      {MOUTHS[face.mouth]}
      {EXTRAS[face.extra](EYES[face.eyes].at(-1)!)}
    </svg>
  )
}

/** How each feature is called in French. */
export const traits = {
  eyes: { 1: 'un œil', 2: 'deux yeux', 3: 'trois yeux' },
  top: { horns: 'des cornes', hat: 'un chapeau', hair: 'trois cheveux', antennae: 'des antennes' },
  mouth: { smile: 'un sourire', sad: 'une moue triste', teeth: 'des dents', tongue: 'la langue tirée' },
  skin: { plain: 'la peau unie', spots: 'des taches', stripes: 'des rayures' },
  extra: { none: 'rien de plus', monocle: 'un monocle', scar: 'une cicatrice', tie: 'une cravate' },
}

/** For screen readers. */
export const describe = (f: MonsterFace) => [traits.eyes[f.eyes], traits.top[f.top], traits.mouth[f.mouth], traits.skin[f.skin], ...(f.extra === 'none' ? [] : [traits.extra[f.extra]])].join(', ')
