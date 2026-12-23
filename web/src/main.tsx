import '@fontsource-variable/dm-sans/wght.css'
import '@fontsource/bowlby-one/400.css'
import './styles.css'
import { render } from 'preact'
import { useEffect } from 'preact/hooks'
import { Defuse } from './screens/Defuse'
import { End } from './screens/End'
import { Home } from './screens/Home'
import { Lobby } from './screens/Lobby'
import { Manual } from './screens/Manual'
import { isDefuser, link, resume, resuming, room } from './store'
import { useWakeLock } from './useWakeLock'

function Screen() {
  const state = room.value
  if (!state) return resuming.value ? <main class="home"><p>On retrouve ta partie…</p></main> : <Home />
  if (state.phase === 'lobby') return <Lobby room={state} />
  if (state.phase === 'ended') return <End room={state} />
  return isDefuser.value ? <Defuse room={state} /> : <Manual room={state} />
}

function App() {
  const playing = room.value?.phase === 'playing'
  const theme = playing && !isDefuser.value ? '#1f3fd1' : '#ffc400'
  useWakeLock(playing)
  useEffect(() => document.querySelector('meta[name=theme-color]')?.setAttribute('content', theme), [theme])
  return (
    <>
      <Screen />
      {link.value === 'retrying' && <p class="banner" role="status">Connexion perdue, on réessaie…</p>}
      {link.value === 'elsewhere' && (
        <button type="button" class="banner" onClick={resume}>Tu joues dans un autre onglet. Touche ici pour reprendre la partie.</button>
      )}
    </>
  )
}

resume()
render(<App />, document.getElementById('app')!)
