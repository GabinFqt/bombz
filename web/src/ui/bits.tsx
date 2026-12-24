// Small drawings and controls used on several screens.
import type { ComponentChildren } from 'preact'
import type { Player } from '../net/protocol'

export type Mood = 'side' | 'up' | 'angry'
const PUPIL = { side: [6, 0], up: [0, -6], angry: [0, 7] } as const

/** The pair of eyes that brings bombs and players to life. Drawn around 0,0. */
export function Eyes({ mood = 'side' }: { mood?: Mood }) {
  const [px, py] = PUPIL[mood]
  return (
    <>
      {[-22, 22].map((x) => (
        <g key={x} transform={`translate(${x})`}>
          <ellipse rx="18" ry="21" fill="#fff" />
          <circle cx={px} cy={py} r="9" fill="#1b1b22" />
          <circle cx={px + 3} cy={py - 3} r="3" fill="#fff" />
        </g>
      ))}
      {mood === 'angry' && <path d="M-42-20-6-10M42-20 6-10" stroke="#1b1b22" stroke-width="8" stroke-linecap="round" />}
    </>
  )
}

export const PLAYER_COLORS = ['#d92b26', '#1f3fd1', '#0f7a6c', '#7a3fb8', '#c2410c', '#be185d', '#475569', '#166534']

export const Face = ({ color, mood }: { color: string; mood?: Mood }) => (
  <svg class="face" viewBox="-55 -55 110 110" aria-hidden="true">
    <circle r="54" fill={color} />
    <Eyes mood={mood} />
  </svg>
)

export const PlayerFace = ({ player, mood }: { player: Player; mood?: Mood }) => (
  <Face color={PLAYER_COLORS[player.color % PLAYER_COLORS.length]!} mood={mood} />
)

export function Strikes({ count, max }: { count: number; max: number }) {
  return (
    <div class="strikes" role="img" aria-label={`${count} sur ${max} erreurs`}>
      {Array.from({ length: max }, (_, i) => (
        <svg key={i} viewBox="0 0 26 26" class={i < count ? 'on' : ''}>
          <path d="M5 5 21 21M21 5 5 21" />
        </svg>
      ))}
    </div>
  )
}

const ICONS = {
  back: 'M15 4 7 12l8 8',
  go: 'M4 12h15M13 5l7 7-7 7',
  next: 'M9 4l8 8-8 8',
  close: 'M5 5l14 14M19 5 5 19',
  left: 'M9 5 4 10l5 5M4 10h10a5 5 0 0 1 0 10',
  right: 'M15 5l5 5-5 5M20 10H10a5 5 0 0 0 0 10',
  plus: 'M12 5v14M5 12h14',
  minus: 'M5 12h14',
  help: 'M8 8.5a4 4 0 1 1 5.5 3.7c-1 .5-1.5 1-1.5 2.3M12 19v.1',
  loud: 'M4 10v4h4l5 4V6l-5 4zM17 9c2 2 2 4 0 6',
  mute: 'M4 10v4h4l5 4V6l-5 4zM17 10l4 4M21 10l-4 4',
  up: 'M4 15l8-8 8 8',
  down: 'M4 9l8 8 8-8',
}

type IconButtonProps = { icon: keyof typeof ICONS; label: string; onClick?: () => void; class?: string; type?: 'submit'; disabled?: boolean }

export const IconButton = ({ icon, label, type, class: extra = '', ...rest }: IconButtonProps) => (
  <button {...rest} type={type ?? 'button'} class={`icon ${extra}`} aria-label={label}>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d={ICONS[icon]} />
    </svg>
  </button>
)

/** How many rounds of a module are done. */
export const Rounds = ({ done, total }: { done: number; total: number }) => (
  <div class="rounds" role="img" aria-label={`Étapes réussies : ${done} sur ${total}`}>
    {Array.from({ length: total }, (_, i) => <i key={i} class={i < done ? 'on' : ''} />)}
  </div>
)

type BigButtonProps = { onClick?: () => void; disabled?: boolean; tone?: 'red' | 'yellow'; children: ComponentChildren }

export const BigButton = ({ tone = 'red', ...rest }: BigButtonProps) => <button type="button" {...rest} class={`big ${tone}`} />
