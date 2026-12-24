import type { ComponentChildren } from 'preact'
import { useContext, useState } from 'preact/hooks'
import type { WeatherIcon } from '../net/protocol'
import { Choice, Style, Title } from './page'
import type { ModuleUI } from './registry'

const cloud = <path d="M14 34a9 9 0 0 1 1-18 13 13 0 0 1 24-2 10 10 0 0 1 0 20z" fill="#fff" />

const ICONS: Record<WeatherIcon, { name: string; drawing: ComponentChildren; phrases: [string, string, string, string] }> = {
  sun: { name: 'soleil', drawing: <><circle cx="26" cy="26" r="10" fill="#ffc400" /><path d="M26 5v5M26 42v5M5 26h5M42 26h5M11 11l4 4M37 37l4 4M41 11l-4 4M11 41l4-4" /></>, phrases: ['Vos glaces ne tiendront pas deux minutes.', 'Crème et parasol, ou finir en homard.', 'Les pingouins ont annulé leur venue.', 'Œuf au plat sur le capot : trois minutes.'] },
  cloud: { name: 'nuages', drawing: <g transform="translate(0 4)">{cloud}</g>, phrases: ['Ciel couleur vieille chaussette, mais sec.', 'Un gros coussin gris cache le ciel.', 'Cinquante nuances de gris, mais rien ne tombe.', 'L’astre du jour boude derrière son rideau.'] },
  rain: { name: 'pluie', drawing: <>{cloud}<path d="M16 40l-2 7M27 40l-2 7M38 40l-2 7" stroke="#2b62f0" /></>, phrases: ['Grande fête chez les escargots.', 'Les canards sont ravis, pas vos chaussures.', 'Le plafond du ciel a une fuite.', 'Votre lessive sera rincée deux fois.'] },
  storm: { name: 'orage', drawing: <>{cloud}<path d="M29 28l-8 10h9l-6 10" stroke="#ffc400" /></>, phrases: ['Là-haut, quelqu’un joue avec l’interrupteur.', 'Débranchez la télé et cachez le chien.', 'Partie de bowling chez les anges, avec flashs.', 'Comptez les secondes entre le flash et le boum.'] },
  snow: { name: 'neige', drawing: <path d="M26 6v40M9 16l34 20M43 16 9 36M20 9l6 6 6-6M20 43l6-6 6 6" stroke="#2b62f0" />, phrases: ['Sortez une carotte et deux boutons.', 'Le jardin a mis sa couette blanche.', 'Votre voiture ? Quelque part sous le blanc.', 'Les luges sortent, les trains rentrent.'] },
  wind: { name: 'vent', drawing: <path d="M5 19h27c9 0 8-13 0-11M5 28h36c9 0 8 13 0 11M5 37h20c8 0 7 10 0 9" />, phrases: ['Tenez bien votre perruque.', 'Votre linge visitera le village voisin.', 'Votre chapeau arrivera avant vous.', 'Les parapluies se retournent, mais restent secs.'] },
}
const ALL = Object.keys(ICONS) as WeatherIcon[]
const TIMES = ['Matin', 'Midi', 'Soir', 'Nuit']

const Icon = ({ name }: { name: WeatherIcon }) => <svg class="weather-icon" viewBox="0 0 52 52" role="img" aria-label={ICONS[name].name}>{ICONS[name].drawing}</svg>

export const weather: ModuleUI<'weather'> = {
  hint: 'Touche les cases pour changer le temps, puis annonce la météo.',

  Mini: () => <span class="mini-row"><Icon name="sun" /><Icon name="storm" /><Icon name="snow" /></span>,

  Panel: ({ view, act }) => {
    const [icons, setIcons] = useState<(WeatherIcon | null)[]>(() => Array(view.times).fill(null))
    const next = (i: number) => setIcons(icons.map((icon, j) => (i === j ? ALL[(icon ? ALL.indexOf(icon) + 1 : 0) % ALL.length]! : icon)))
    const ready = icons.filter((icon) => icon !== null)
    return (
      <div class="weather-panel">
        <p class="drink-name">{view.city}</p>
        <div class="times" style={{ gridTemplateColumns: `repeat(${view.times}, minmax(0, 1fr))` }}>
          {TIMES.slice(0, view.times).map((time, i) => (
            <button key={time} type="button" onClick={() => next(i)}>{time}{icons[i] ? <Icon name={icons[i]!} /> : <span class="unknown">?</span>}</button>
          ))}
        </div>
        <button type="button" class="plain dark" disabled={ready.length < view.times} onClick={() => act({ icons: ready })}>Annoncer</button>
      </div>
    )
  },

  Page: ({ page }) => (
    <>
      <Title>Le bulletin météo</Title>
      <Choice items={page.cities} name={(c) => c.name} label="Ville" class="said drinks" prompt="Choisis la ville écrite sur la bombe. Attention, certaines se ressemblent !">
        {(city) => <ul class="bulletin">{city.times.map((f, i) => <li key={i}><b>{TIMES[i]}</b>{ICONS[f.icon].phrases[f.phrase]}</li>)}</ul>}
      </Choice>
      {useContext(Style) === 'guided' && (
        <>
          <h3>Les temps possibles</h3>
          <ul class="codes three">{ALL.map((icon) => <li key={icon}><Icon name={icon} />{ICONS[icon].name}</li>)}</ul>
        </>
      )}
    </>
  ),

  note: () => 'la météo est imprimée à l’envers : le dernier temps est celui du matin.',

  explain: ({ icons }) => `Il fallait annoncer : ${icons.map((icon, i) => `${TIMES[i]!.toLowerCase()} ${ICONS[icon].name}`).join(', ')}.`,
}
