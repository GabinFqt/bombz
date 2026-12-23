import { isHost, leave, send } from '../store'
import { IconButton } from './bits'

/** Stops the game for everybody if you are the host, or else just leaves it. */
export function QuitButton() {
  const host = isHost.value
  const quit = () => {
    if (!confirm(host ? 'Arrêter la partie pour tout le monde ?' : 'Quitter la partie ?')) return
    if (host) send({ type: 'toLobby' })
    else leave()
  }
  return <IconButton icon="close" class="quiet" label={host ? 'Arrêter la partie' : 'Quitter la partie'} onClick={quit} />
}
