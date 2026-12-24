import { wantName } from '../modules/needies'
import { modules } from '../modules/registry'
import type { Award, Fatal, RoomState } from '../net/protocol'
import { isHost, send } from '../store'
import { summary } from '../progress'
import { dayText, duration, levelName, plural } from '../text'
import { BigButton, Eyes, PlayerFace } from '../ui/bits'
import { ShareButton } from '../ui/ShareButton'
import { Star } from './Home'
import { dailyScore } from './LevelMenu'

const AWARDS: Record<Award['kind'], (n: number) => [title: string, reason: string]> = {
  calm: (n) => ['sang-froid', `${plural(n, 'module')} sans une erreur sur ses pages`],
  steady: () => ['mains d’acier', 'aucune erreur'],
  nervous: (n) => ['ciseaux nerveux', plural(n, 'erreur')],
  lost: (n) => ['page introuvable', `${plural(n, 'erreur')} sur ses pages`],
  fastest: (n) => ['éclair', `un module en ${plural(n, 'seconde')}`],
}

function explain({ kind, answer }: Fatal) {
  if (kind === 'cooker') return 'Il fallait lâcher la vapeur de la cocotte-minute à temps.'
  if (kind === 'baby') return `Le bébé criait ${answer.cry} : il voulait ceci : ${wantName(answer.want)}.`
  return (modules[kind].explain as (a: unknown) => string)(answer)
}

export function End({ room }: { room: RoomState }) {
  const { result } = room
  if (!result) return null
  const next = room.players.find((p) => p.id === room.defuser)
  const host = room.players.find((p) => p.id === room.host)
  return (
    <main class={`end ${result.won ? 'won' : 'lost'}`}>
      {result.won ? <Party /> : <Blast />}
      <section>
        <h1>{result.won ? 'Désamorcée\u00a0!' : 'BOUM'}</h1>
        {result.won ? (
          <p class="sum">Il restait {duration(result.leftMs)} et {plural(result.level.strikes - result.strikes, 'vie')}.</p>
        ) : (
          <div class="card">
            <h2>{result.fatal ? 'Ce qu’il fallait faire' : 'Trop tard'}</h2>
            <p>{result.fatal ? explain(result.fatal) : 'Le chrono est arrivé à zéro.'}</p>
            <p>{plural(result.solved, 'module')} sur {result.total}.</p>
          </div>
        )}
        <ul class="card awards">
          {result.awards.map((a) => {
            const player = room.players.find((p) => p.id === a.player)
            if (!player) return null
            const [title, reason] = AWARDS[a.kind](a.value)
            return <li key={a.kind}><PlayerFace player={player} mood="up" /><span><b>{player.name}, {title}</b>{reason}</span></li>
          })}
        </ul>
        {room.streak > 1 && <p class="streak">{room.streak} bombes désamorcées d’affilée !</p>}
        {result.level.date && <ShareButton label="Partager le résultat" text={`Bombz du ${dayText(result.level.date)} : ${dailyScore(summary(result))}.`} url={location.origin} />}
        {result.won && room.level.id !== result.level.id && <p class="sum">Niveau suivant : {levelName(room.level)}</p>}
        {isHost.value ? (
          <BigButton tone={result.won ? 'red' : 'yellow'} onClick={() => send({ type: 'toLobby' })}>
            {next?.id === room.you ? 'À toi la bombe' : `Au tour de ${next?.name}`}
          </BigButton>
        ) : (
          <p class="waiting">{host?.name} prépare la suite…</p>
        )}
      </section>
    </main>
  )
}

const CONFETTI = Array.from({ length: 40 }, (_, i) => ({
  x: (i * 97) % 390, y: (i * 61) % 380, turn: (i * 47) % 180, fill: ['#d92b26', '#2b62f0', '#fff', '#1b1b22'][i % 4],
}))

const Party = () => (
  <svg class="picture" viewBox="0 0 390 420" aria-hidden="true">
    {CONFETTI.map((c, i) => <rect key={i} width="14" height="8" rx="2" fill={c.fill} transform={`translate(${c.x} ${c.y}) rotate(${c.turn})`} />)}
    <circle cx="195" cy="296" r="116" fill="#1b1b22" />
    <path d="M293 234a116 116 0 0 1-187 137 132 132 0 0 0 187-137z" fill="#0b0b10" />
    <path d="M150 282q14-20 28 0M212 282q14-20 28 0" stroke="#fff" stroke-width="9" fill="none" stroke-linecap="round" />
    <path d="M152 318h86c-4 44-82 44-86 0z" fill="#fff" />
    <path d="M150 188 206 74l44 118c-28 14-74 12-100-4z" fill="#d92b26" />
    <circle cx="206" cy="72" r="15" fill="#fff" />
  </svg>
)

const Blast = () => (
  <svg class="picture" viewBox="-195 -190 390 380" aria-hidden="true">
    <Star r={330} fill="#f0605a" />
    <Star r={176} fill="#ffc400" />
    <Star r={100} fill="#fff" />
    <g transform="translate(0 -6) scale(.95)"><Eyes mood="up" /></g>
    <path d="M-17 34q17-14 34 0" stroke="#1b1b22" stroke-width="8" fill="none" stroke-linecap="round" />
  </svg>
)
