// What this browser remembers from one evening to the next. There are no accounts.
import type { Level, Result } from './net/protocol'

const STARS_KEY = 'bombz.stars'
const DAILY_KEY = 'bombz.daily'
const GUIDE_KEY = 'bombz.guide'

type Daily = { date: string; won: boolean; seconds: number; strikes: number }

function read<T>(key: string, fallback: T): T {
  try {
    return JSON.parse(localStorage.getItem(key) ?? 'null') ?? fallback
  } catch {
    return fallback
  }
}

const write = (key: string, value: unknown) => localStorage.setItem(key, JSON.stringify(value))

/** Best result on each level of the story: three stars, less one for each mistake. */
export const stars = () => read<Record<string, number>>(STARS_KEY, {})

/** How the daily bomb of that date went, if it has been played here. */
export function daily(date?: string) {
  const last = read<Daily | null>(DAILY_KEY, null)
  return last && last.date === date ? last : null
}

export const summary = ({ level, won, leftMs, strikes }: Result): Daily => ({
  date: level.date ?? '', won, seconds: Math.round(level.seconds - leftMs / 1000), strikes,
})

export function record(result: Result) {
  const { level, won, strikes } = result
  if (level.date) {
    // The first try is the one that counts.
    if (!daily(level.date)) write(DAILY_KEY, summary(result))
  } else if (won && level.id !== 'custom') {
    const all = stars()
    write(STARS_KEY, { ...all, [level.id]: Math.max(all[level.id] ?? 0, 3 - strikes) })
  }
}

/** The first level of the story that has not been won yet. */
export function nextLevel(levels: Level[]) {
  const done = stars()
  const story = levels.filter((l) => !l.date)
  return (story.find((l) => !done[l.id]) ?? story.at(-1))?.id
}

export function needsGuide() {
  const first = !read(GUIDE_KEY, false)
  write(GUIDE_KEY, true)
  return first
}
