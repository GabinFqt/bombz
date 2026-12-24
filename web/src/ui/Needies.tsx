import { useState } from 'preact/hooks'
import { needies as kinds } from '../modules/needies'
import type { Needy } from '../net/protocol'
import { send } from '../store'
import { IconButton } from './bits'

/** The modules that wake up now and then. They can be calmed down without leaving the module in progress. */
export function Needies({ needies }: { needies: Needy[] }) {
  const [open, setOpen] = useState<number | null>(null)
  if (needies.length === 0) return null
  const needy = open === null ? undefined : needies[open]
  const { name, Panel } = kinds[needy?.kind ?? 'cooker']
  const give = (gift: string) => send({ type: 'tend', needy: open!, gift })
  return (
    <>
      <div class="needies">
        {needies.map((n, i) => {
          const { name, Icon } = kinds[n.kind]
          return (
            <button key={n.kind} type="button" class={n.awake ? 'awake' : ''} disabled={!n.awake} onClick={() => setOpen(i)}>
              <Icon />
              <span>{name}<b>{n.awake ? ' : vite !' : ' dort'}</b></span>
              {n.awake && <Patience left={n.leftMs ?? 0} />}
            </button>
          )
        })}
      </div>
      {needy?.awake && (
        <section class="needy-panel" role="dialog" aria-label={name}>
          <div class="row"><h2>{name}</h2><IconButton icon="close" label="Fermer" class="dark" onClick={() => setOpen(null)} /></div>
          <Patience left={needy.leftMs ?? 0} />
          <Panel key={needy.cry} needy={needy} give={give} />
        </section>
      )}
    </>
  )
}

/** A bar that empties by itself in 25 seconds: nothing to redraw. */
const Patience = ({ left }: { left: number }) => <i class="patience" style={{ '--left': `${left}ms` }} />
