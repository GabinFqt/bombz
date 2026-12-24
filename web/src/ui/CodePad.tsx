import { useState } from 'preact/hooks'

type Props = { length: number; label: string; onSubmit: (code: string) => void }

/** A screen, ten digits and a button to confirm. */
export function CodePad({ length, label, onSubmit }: Props) {
  const [code, setCode] = useState('')
  const submit = () => {
    onSubmit(code)
    setCode('')
  }
  return (
    <>
      <div class="code">
        <output aria-label="Code">{code.padEnd(length, '–')}</output>
        <button type="button" class="plain" disabled={!code} onClick={() => setCode('')}>Effacer</button>
      </div>
      <div class="keypad">
        {[...'1234567890'].map((n) => (
          <button key={n} type="button" disabled={code.length === length} onClick={() => setCode((c) => c + n)}>{n}</button>
        ))}
      </div>
      <button type="button" class="plain dark" disabled={code.length < length} onClick={submit}>{label}</button>
    </>
  )
}
