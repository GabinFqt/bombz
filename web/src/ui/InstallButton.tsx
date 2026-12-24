import { signal } from '@preact/signals'
import { useState } from 'preact/hooks'

/** What Chrome, Edge and Samsung Internet give to a page that can be installed. */
type InstallPrompt = Event & { prompt: () => Promise<unknown> }

const prompt = signal<InstallPrompt | null>(null)
// It comes once, while the page loads.
addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault()
  prompt.value = e as InstallPrompt
})
addEventListener('appinstalled', () => (prompt.value = null))

const installed = matchMedia('(display-mode: standalone)').matches
// Apple has no prompt: players have to go through the share menu. iPads say they are Macs.
const isApple = /iPhone|iPad/.test(navigator.userAgent) || (navigator.userAgent.includes('Mac') && navigator.maxTouchPoints > 1)

/** Shown only when the game can be installed and is not yet. */
export function InstallButton() {
  const [help, setHelp] = useState(false)
  if (installed || !(prompt.value || isApple)) return null
  if (help) return <p class="install-help" role="status">Touche <b>Partager</b> dans ton navigateur, puis <b>Sur l’écran d’accueil</b>.</p>
  function onClick() {
    if (!prompt.value) return setHelp(true)
    prompt.value.prompt()
    prompt.value = null // it works only once
  }
  return <button type="button" class="link" onClick={onClick}>Installer le jeu</button>
}
