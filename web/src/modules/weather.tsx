import type { ComponentChildren } from 'preact'
import { useState } from 'preact/hooks'
import type { WeatherIcon } from '../net/protocol'
import type { ModuleUI } from './registry'

const cloud = <path d="M14 34a9 9 0 0 1 1-18 13 13 0 0 1 24-2 10 10 0 0 1 0 20z" fill="#fff" />

const ICONS: Record<WeatherIcon, { name: string; drawing: ComponentChildren; phrases: [string, string] }> = {
  sun: { name: 'soleil', drawing: <><circle cx="26" cy="26" r="10" fill="#ffc400" /><path d="M26 5v5M26 42v5M5 26h5M42 26h5M11 11l4 4M37 37l4 4M41 11l-4 4M11 41l4-4" /></>, phrases: ['Vos glaces ne tiendront pas deux minutes.', 'Crème et parasol, ou finir en homard.'] },
  cloud: { name: 'nuages', drawing: <g transform="translate(0 4)">{cloud}</g>, phrases: ['Ciel couleur vieille chaussette, mais sec.', 'Un gros coussin gris cache le ciel.'] },
  rain: { name: 'pluie', drawing: <>{cloud}<path d="M16 40l-2 7M27 40l-2 7M38 40l-2 7" stroke="#2b62f0" /></>, phrases: ['Grande fête chez les escargots.', 'Les canards sont ravis, pas vos chaussures.'] },
  storm: { name: 'orage', drawing: <>{cloud}<path d="M29 28l-8 10h9l-6 10" stroke="#ffc400" /></>, phrases: ['Là-haut, quelqu’un joue avec l’interrupteur.', 'Débranchez la télé et cachez le chien.'] },
  snow: { name: 'neige', drawing: <path d="M26 6v40M9 16l34 20M43 16 9 36M20 9l6 6 6-6M20 43l6-6 6 6" stroke="#2b62f0" />, phrases: ['Sortez une carotte et deux boutons.', 'Le jardin a mis sa couette blanche.'] },
  wind: { name: 'vent', drawing: <path d="M5 19h27c9 0 8-13 0-11M5 28h36c9 0 8 13 0 11M5 37h20c8 0 7 10 0 9" />, phrases: ['Tenez bien votre perruque.', 'Votre linge visitera le village voisin.'] },
}
const ALL = Object.keys(ICONS) as WeatherIcon[]
const TIMES = ['Matin', 'Midi', 'Soir']

const Icon = ({ name }: { name: WeatherIcon }) => <svg class="weather-icon" viewBox="0 0 52 52" role="img" aria-label={ICONS[name].name}>{ICONS[name].drawing}</svg>

export const weather: ModuleUI<'weather'> = {
  hint: 'Touche les cases pour changer le temps, puis annonce la météo.',

  Mini: () => <span class="mini-row"><Icon name="sun" /><Icon name="storm" /><Icon name="snow" /></span>,

  Panel: ({ view, act }) => {
    const [icons, setIcons] = useState<(WeatherIcon | null)[]>([null, null, null])
    const next = (i: number) => setIcons(icons.map((icon, j) => (i === j ? ALL[(icon ? ALL.indexOf(icon) + 1 : 0) % ALL.length]! : icon)))
    const ready = icons.filter((icon) => icon !== null)
    return (
      <div class="weather-panel">
        <p class="drink-name">{view.city}</p>
        <div class="times">
          {TIMES.map((time, i) => (
            <button key={time} type="button" onClick={() => next(i)}>{time}{icons[i] ? <Icon name={icons[i]!} /> : <span class="unknown">?</span>}</button>
          ))}
        </div>
        <button type="button" class="plain dark" disabled={ready.length < TIMES.length} onClick={() => act({ icons: ready })}>Annoncer</button>
      </div>
    )
  },

  Page: ({ page }) => {
    const [at, setAt] = useState<number | null>(null)
    return (
      <>
        <h2>Le bulletin météo</h2>
        <div class="said drinks" role="group" aria-label="Ville">
          {page.cities.map((c, i) => <button key={c.name} type="button" aria-pressed={i === at} onClick={() => setAt(i)}>{c.name}</button>)}
        </div>
        {at === null ? (
          <p>Choisis la ville écrite sur la bombe. Attention, certaines se ressemblent !</p>
        ) : (
          <ul class="bulletin">
            {page.cities[at]!.times.map((f, i) => <li key={i}><b>{TIMES[i]}</b>{ICONS[f.icon].phrases[f.phrase]}</li>)}
          </ul>
        )}
        <h3>Les temps possibles</h3>
        <ul class="codes three">{ALL.map((icon) => <li key={icon}><Icon name={icon} />{ICONS[icon].name}</li>)}</ul>
      </>
    )
  },

  explain: ({ icons }) => `Il fallait annoncer : ${icons.map((icon, i) => `${TIMES[i]!.toLowerCase()} ${ICONS[icon].name}`).join(', ')}.`,
}
