import type { Glitch, RoomState } from '../net/protocol'
import { send } from '../store'
import { Grime } from './Grime'

function announce({ kind, player, other }: Glitch, room: RoomState) {
  const name = (id?: string) => room.players.find((p) => p.id === id)?.name ?? 'Quelqu’un'
  const you = player === room.you
  switch (kind) {
    case 'soot':
      return you ? 'La bombe crache de la suie. Frotte l’écran !' : `De la suie partout : ${name(player)} ne voit plus rien !`
    case 'coffee':
      return you ? 'Du café sur ton manuel. Frotte !' : `${name(player)} a renversé du café sur le manuel.`
    case 'clock':
      return 'Le chrono est en panne. Il continue sans vous le dire !'
    case 'swap':
      if (you || other === room.you) return `Tu viens d’échanger tes pages avec ${name(you ? other : player)} !`
      return `${name(player)} et ${name(other)} ont échangé leurs pages.`
  }
}

/** What goes wrong during the game, apart from the players. */
export function Glitches({ room }: { room: RoomState }) {
  const { glitch } = room
  if (!glitch) return null
  const { kind, id, player } = glitch
  return (
    <>
      {(kind === 'soot' || kind === 'coffee') && player === room.you && <Grime key={`grime${id}`} kind={kind} onClean={() => send({ type: 'wipe' })} />}
      <p key={id} class="glitch" role="alert"><b>Panne !</b> {announce(glitch, room)}</p>
    </>
  )
}
