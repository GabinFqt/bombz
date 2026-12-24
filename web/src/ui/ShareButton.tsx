import { useState } from 'preact/hooks'
import { share } from './share'

export function ShareButton({ text, url, label }: { text: string; url: string; label: string }) {
  const [copied, setCopied] = useState(false)
  async function onClick() {
    if (!(await share(text, url))) return
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }
  return <button type="button" class="plain dark" onClick={onClick}>{copied ? 'Copié !' : label}</button>
}
