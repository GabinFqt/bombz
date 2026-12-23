// French wording shared by several screens.
import type { ButtonColor, EdgeTest, Kind, WireColor } from './net/protocol'

export const kindName: Record<Kind, string> = { wires: 'Fils', button: 'Bouton', glyphs: 'Gribouillis', word: 'Mot secret' }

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

export const missionName: Record<string, string> = { calm: 'Tranquille', tense: 'Tendu', panic: 'Panique' }

export const ordinal = (n: number) => (n === 1 ? '1er' : `${n}e`)
export const plural = (n: number, word: string) => `${n} ${word}${n > 1 ? 's' : ''}`

export function duration(ms: number) {
  const s = Math.ceil(ms / 1000)
  const minutes = Math.floor(s / 60)
  return minutes ? `${minutes} min ${String(s % 60).padStart(2, '0')}` : plural(s, 'seconde')
}
