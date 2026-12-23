import { useEffect, useState } from 'preact/hooks'
import type { Player, RoomState } from '../net/protocol'
import { isHost, leave, send } from '../store'
import { missionName, plural } from '../text'
import { BigButton, IconButton, PlayerFace } from '../ui/bits'

export function Lobby({ room }: { room: RoomState }) {
  const host = isHost.value
  const online = room.players.filter((p) => p.online)
  const defuser = room.players.find((p) => p.id === room.defuser)
  const blocker = online.length < 2 ? 'Il faut être au moins deux.' : !defuser?.online ? 'Le démineur est déconnecté.' : null
  const pickRandom = () => {
    const others = online.filter((p) => p.id !== room.defuser)
    const lucky = others[Math.floor(Math.random() * others.length)]
    if (lucky) send({ type: 'setDefuser', player: lucky.id })
  }

  return (
    <main class="lobby">
      <Invitation code={room.code} />
      <section class="setup">
        <div class="row">
          <h2>{plural(room.players.length, 'joueur')}</h2>
          {host && online.length > 1 && <button type="button" class="link" onClick={pickRandom}>Changer au hasard</button>}
        </div>
        <ul class="players">
          {room.players.map((p) => <PlayerCard key={p.id} player={p} room={room} />)}
        </ul>
        <p>{host ? 'Touche un joueur pour lui confier la bombe. ' : ''}Le manuel est partagé entre les autres.</p>
        <h2>La mission</h2>
        <fieldset class="missions" disabled={!host} aria-label="Mission">
          {room.missions.map((m) => (
            <label key={m.id} class={m.id === room.mission ? 'on' : ''}>
              <input type="radio" name="mission" checked={m.id === room.mission} onChange={() => send({ type: 'setMission', mission: m.id })} />
              <b>{missionName[m.id] ?? m.id}</b>
              <span>{m.modules} modules</span>
              <span>{m.seconds / 60} min</span>
            </label>
          ))}
        </fieldset>
        {room.missions.find((m) => m.id === room.mission)?.hurry && <p>Le chrono accélère à chaque erreur.</p>}
      </section>
      <footer>
        {host ? (
          <>
            {blocker && <p>{blocker}</p>}
            <BigButton onClick={() => send({ type: 'start' })} disabled={blocker !== null}>Allumer la mèche</BigButton>
          </>
        ) : (
          <p class="waiting">{room.players.find((p) => p.id === room.host)?.name} va allumer la mèche…</p>
        )}
      </footer>
    </main>
  )
}

function Invitation({ code }: { code: string }) {
  const [copied, setCopied] = useState(false)
  const [qr, setQr] = useState({ path: '', size: 25 })
  const link = `${location.origin}/#${code}`

  useEffect(() => {
    let current = true
    // Only this screen needs the QR code library.
    import('uqr').then(({ encode }) => {
      const { data, size } = encode(link, { border: 0 })
      const path = data.map((row, y) => row.map((on, x) => (on ? `M${x} ${y}h1v1h-1z` : '')).join('')).join('')
      if (current) setQr({ path, size })
    })
    return () => void (current = false)
  }, [link])

  async function share() {
    try {
      if (navigator.share) return await navigator.share({ title: 'Bombz', text: `Rejoins ma partie de Bombz, code ${code}`, url: link })
      await navigator.clipboard.writeText(link)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      // The player closed the share sheet, or the browser refused: the code is on screen anyway.
    }
  }

  return (
    <header class="invitation">
      <div class="row">
        <IconButton icon="back" label="Quitter la partie" class="dark" onClick={leave} />
        <h1>Le salon</h1>
      </div>
      <div class="row">
        <div>
          <span>Code de la partie</span>
          <strong>{code}</strong>
          <button type="button" class="plain dark" onClick={share}>{copied ? 'Lien copié' : 'Envoyer le lien'}</button>
        </div>
        <svg class="qr" viewBox={`-2 -2 ${qr.size + 4} ${qr.size + 4}`} role="img" aria-label="QR code pour rejoindre la partie"><path d={qr.path} /></svg>
      </div>
    </header>
  )
}

function PlayerCard({ player, room }: { player: Player; room: RoomState }) {
  const you = player.id === room.you
  const defuser = player.id === room.defuser
  const role = !player.online ? 'Déconnecté' : defuser ? 'Démineur' : 'Expert'
  return (
    <li class={`${defuser ? 'defuser' : ''} ${player.online ? '' : 'offline'}`}>
      <button type="button" class="pick" disabled={!isHost.value || defuser} onClick={() => send({ type: 'setDefuser', player: player.id })} aria-label={`Confier la bombe à ${player.name}`}>
        <PlayerFace player={player} mood={defuser ? 'up' : 'side'} />
      </button>
      <div>
        {you ? <NameInput name={player.name} /> : <b>{player.name}</b>}
        <span>{role}{you && ' (toi)'}</span>
      </div>
    </li>
  )
}

function NameInput({ name }: { name: string }) {
  const rename = (el: HTMLInputElement) => {
    const next = el.value.trim()
    if (next && next !== name) send({ type: 'rename', name: next })
    else el.value = name
  }
  return (
    <input class="name" aria-label="Ton nom" maxLength={14} defaultValue={name} key={name} autocomplete="off"
      onBlur={(e) => rename(e.currentTarget)} onKeyDown={(e) => e.key === 'Enter' && e.currentTarget.blur()} />
  )
}
