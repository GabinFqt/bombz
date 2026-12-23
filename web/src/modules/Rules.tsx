import type { ComponentChildren } from 'preact'

export type RuleLine = { icon?: ComponentChildren; when: string; then: string }

/** Rules to read from top to bottom, where the first true one wins. */
export const Rules = ({ lines }: { lines: RuleLine[] }) => (
  <ol class="rules">
    {lines.map(({ icon, when, then }, i) => (
      <li key={i}>
        {icon}
        <span>{when}<b>{then}</b></span>
      </li>
    ))}
  </ol>
)

export const ReadDown = () => <p>Lis de haut en bas. La première phrase vraie gagne.</p>
