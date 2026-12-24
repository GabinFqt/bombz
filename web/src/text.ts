// French wording shared by several screens.
import type { ButtonColor, Direction, EdgeTest, Kind, Level, WireColor } from './net/protocol'

export const kindName: Record<Kind, string> = {
  wires: 'Fils', button: 'Bouton', glyphs: 'Gribouillis', mixup: 'Malentendu',
  maze: 'Labyrinthe', suspect: 'Portrait-robot', disco: 'Disco', safe: 'Coffre-fort', cocktail: 'Cocktail', relay: 'Relais',
  moles: 'Taupes', scale: 'Balance', weather: 'Météo', pizza: 'Pizza', phone: 'Téléphone', pipes: 'Tuyaux',
  morse: 'Morse', twister: 'Ne ris pas',
}

export const colorName: Record<WireColor | ButtonColor, string> = {
  red: 'rouge', white: 'blanc', blue: 'bleu', yellow: 'jaune', black: 'noir',
}

export const edgeText: Record<EdgeTest, string> = {
  manyBatteries: 'plus de 2 piles',
  fewBatteries: '2 piles ou moins',
  serialEven: 'numéro de série pair',
  serialOdd: 'numéro de série impair',
  lightOn: 'voyant allumé',
  lightOff: 'voyant éteint',
}

export const directionText: Record<Direction, string> = { up: 'en haut', down: 'en bas', left: 'à gauche', right: 'à droite' }

export const chapters = [
  { title: 'Apprentis démineurs', text: 'Des modules simples, pour prendre le coup de main.' },
  { title: 'Ça se corse', text: 'De nouveaux modules, où il faut vraiment s’écouter.' },
  { title: 'Sueurs froides', text: 'Des modules plus durs, et un manuel sans un seul conseil.' },
  { title: 'Rien ne va plus', text: 'Le manuel n’a plus de noms, et des pages ne servent à rien. En prime : des pannes, et un module capricieux.' },
  { title: 'Panique totale', text: 'Les modules les plus durs, un manuel coupé en deux, et un chrono qui accélère à la première erreur. La deuxième est fatale.' },
  { title: 'Cauchemar', text: 'Aucune erreur permise. Bonne chance.' },
]

export const capitalized = (s: string) => s[0]!.toUpperCase() + s.slice(1)
export const ordinal = (n: number) => (n === 1 ? '1er' : `${n}e`)
export const plural = (n: number, word: string) => `${n} ${word}${n > 1 ? 's' : ''}`

export function duration(ms: number) {
  const s = Math.ceil(ms / 1000)
  const minutes = Math.floor(s / 60)
  return minutes ? `${minutes} min ${String(s % 60).padStart(2, '0')}` : plural(s, 'seconde')
}

const minutes = (seconds: number) => (seconds % 60 ? `${Math.floor(seconds / 60)} min ${String(seconds % 60).padStart(2, '0')}` : `${seconds / 60} min`)

export const levelText = (l: Level) => [plural(l.modules, 'module'), minutes(l.seconds), ...(l.glitches ? [plural(l.glitches, 'panne')] : []), ...(l.needies ? [`${l.needies} capricieux`] : [])]

export const dayText = (date: string) => new Date(`${date}T12:00:00Z`).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long' })

export function levelName({ id, date }: Level) {
  if (date) return `Bombe du ${dayText(date)}`
  if (id === 'custom') return 'Bombe sur mesure'
  return `${id} ${chapters[Number(id[0]) - 1]?.title ?? ''}`
}
