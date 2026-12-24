import '@fontsource-variable/dm-sans/wght.css'
import '@fontsource/bowlby-one/400.css'
import './styles.css'
import { render } from 'preact'
import { useEffect } from 'preact/hooks'
import type { RoomState } from './net/protocol'
import { Defuse } from './screens/Defuse'
import { End } from './screens/End'
import { Guide } from './screens/Guide'
import { Home } from './screens/Home'
import { LevelMenu } from './screens/LevelMenu'
import { Lobby } from './screens/Lobby'
import { Manual } from './screens/Manual'
import { isDefuser, layer, link, resume, resuming, room } from './store'
import { Glitches } from './ui/Glitches'
import { useWakeLock } from './useWakeLock'

function Screen() {
  const state = room.value
  if (layer.value === 'guide') return <Guide />
  if (!state) return resuming.value ? <main class="home"><p>On retrouve ta partie…</p></main> : <Home />
  if (state.phase === 'lobby') return layer.value === 'levels' ? <LevelMenu room={state} /> : <Lobby room={state} />
  if (state.phase === 'ended') return <End room={state} />
  return isDefuser.value ? <Defuse room={state} /> : <Manual key={hand(state)} room={state} />
}

/** Changes when the player gets other pages: the manual then starts afresh. */
const hand = (state: RoomState) => state.manual?.map((p) => p.kind + (p.half ?? '')).join()

function App() {
  const playing = room.value?.phase === 'playing'
  const theme = playing && !isDefuser.value ? '#1f3fd1' : '#ffc400'
  useWakeLock(playing)
  useEffect(() => document.querySelector('meta[name=theme-color]')?.setAttribute('content', theme), [theme])
  return (
    <>
      <Screen />
      {playing && room.value && <Glitches room={room.value} />}
      {link.value === 'retrying' && <p class="banner" role="status">Connexion perdue, on réessaie…</p>}
      {link.value === 'elsewhere' && (
        <button type="button" class="banner" onClick={resume}>Tu joues dans un autre onglet. Touche ici pour reprendre la partie.</button>
      )}
    </>
  )
}

resume()
render(<App />, document.getElementById('app')!)
