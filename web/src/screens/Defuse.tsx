import type { JSX } from 'preact'
import { useEffect } from 'preact/hooks'
import { Bomb3D } from '../bomb/Bomb3D'
import { resetSpin } from '../bomb/useSpin'
import { modules } from '../modules/registry'
import type { ManualStyle, Needy, RoomState, Slot, Status } from '../net/protocol'
import { act, angry, closeLayer, openSlot } from '../store'
import { kindName, plural } from '../text'
import { Face, IconButton, Strikes } from '../ui/bits'
import { Needies } from '../ui/Needies'
import { QuitButton } from '../ui/QuitButton'
import { Timer } from '../ui/Timer'

export function Defuse({ room }: { room: RoomState }) {
  const { bomb, status } = room
  const { manual } = room.level
  useEffect(() => resetSpin, []) // on the way out, for the next bomb
  if (!bomb || !status) return null
  const index = openSlot.value
  const slot = index === null ? undefined : bomb.slots[index]
  if (slot) return <ModuleScreen key={index} slot={slot} index={index!} status={status} needies={bomb.needies} manual={manual} />
  return (
    <main class="defuse">
      <header class="bar">
        <QuitButton />
        <span>{status.solved} sur {status.total}</span>
        <Strikes count={status.strikes} max={status.max} />
      </header>
      <Needies needies={bomb.needies} />
      <Bomb3D slots={bomb.slots} edgework={bomb.edgework} status={status} named={manual !== 'blind'} />
    </main>
  )
}

/** What the bomb says when the manual gives no advice either. */
const TAUNTS = ['Tic, tac, tic, tac.', 'Moi, je n’ai rien dit.', 'Prends ton temps. Enfin, le mien.', 'Ne me regarde pas comme ça.']

type ModuleScreenProps = { slot: Slot; index: number; status: Status; needies: Needy[]; manual: ManualStyle }

function ModuleScreen({ slot, index, status, needies, manual }: ModuleScreenProps) {
  const ui = modules[slot.kind]
  const Panel = ui.Panel as (props: { view: unknown; act: typeof onAct }) => JSX.Element
  const onAct = (action: Parameters<typeof act>[1]) => act(index, action)

  useEffect(() => {
    if (!slot.solved) return
    const timer = setTimeout(closeLayer, 1300)
    return () => clearTimeout(timer)
  }, [slot.solved])

  const mood = angry.value && !slot.solved ? 'angry' : 'side'
  const left = status.max - status.strikes
  const quiet = manual === 'guided' ? ui.hint : TAUNTS[index % TAUNTS.length]
  const message = slot.solved ? 'Bien joué. Module désamorcé !' : mood === 'angry' ? `Raté ! Encore ${plural(left, 'erreur')} et je saute.` : quiet
  return (
    <main class={`module ${mood === 'angry' ? 'shaking' : ''}`}>
      <header class="bar">
        <IconButton icon="back" label="Revenir à la bombe" class="dark" onClick={closeLayer} />
        <Timer status={status} ticking />
        <Strikes count={status.strikes} max={status.max} />
      </header>
      <Needies needies={needies} />
      {manual !== 'blind' && <h1>{kindName[slot.kind]}</h1>}
      <div class="frame" inert={slot.solved}><Panel view={slot.view} act={onAct} /></div>
      <div class="mascot">
        <Face color="#1b1b22" mood={mood} />
        <p aria-live="polite">{message}</p>
      </div>
    </main>
  )
}
