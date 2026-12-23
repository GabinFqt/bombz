// Messages exchanged with the server. Mirrors backend/internal/room/view.go and
// the module views and manual pages of backend/internal/game.

export type EdgeTest = 'manyBatteries' | 'fewBatteries' | 'serialEven' | 'serialOdd' | 'lightOn' | 'lightOff'
export type Edgework = { serial: string; batteries: number; light: boolean }

export type WireColor = 'red' | 'white' | 'blue' | 'yellow' | 'black'
export type WireRule = {
  test: 'none' | 'many' | 'first' | 'last' | 'else'
  color?: WireColor
  edge?: EdgeTest
  /** Position counted from 1, or 0 for the last wire (of cutColor, if set). */
  cut: number
  cutColor?: WireColor
}

export type ButtonColor = 'red' | 'blue' | 'yellow' | 'white'
export type ButtonRule = { label?: string; color?: ButtonColor; edge?: EdgeTest; hold: boolean }

export type Glyph =
  | 'cyclops' | 'spiral' | 'cactus' | 'fish' | 'tongue' | 'fork'
  | 'ghost' | 'umbrella' | 'snail' | 'crown' | 'mustache' | 'ufo'

export type Direction = 'up' | 'down' | 'left' | 'right'
/** Cells are numbered from left to right, then from top to bottom. */
export type MazeMark = { glyph: Glyph; cell: number }
/** Walls on the right of each cell, and below it. */
export type MazePlan = { east: boolean[]; south: boolean[]; marks: MazeMark[] }

export type MonsterFace = {
  eyes: 1 | 2 | 3
  top: 'horns' | 'hat' | 'hair' | 'antennae'
  mouth: 'smile' | 'sad' | 'teeth' | 'tongue'
  skin: 'plain' | 'spots' | 'stripes'
}
export type MonsterColor = 'green' | 'purple' | 'orange' | 'pink'

export type Bottle = 'grenadine' | 'pineapple' | 'mint' | 'coconut'
export type Pour = { bottle: Bottle; level: number }

export type RelayCode = { glyph: Glyph; name: string }
export type RelayPattern = { name: string; up: boolean[] }

/** For each kind of module: what the defuser sees, the manual page, the answer. */
export type Modules = {
  wires: {
    view: { colors: WireColor[]; cut: boolean[] }
    page: Record<string, WireRule[]>
    answer: { wire: number; color: WireColor }
    action: { wire: number }
  }
  button: {
    view: { label: string; color: ButtonColor; pressed: boolean; strip?: ButtonColor }
    page: { rules: ButtonRule[]; release: Record<ButtonColor, number> }
    answer: { hold: false } | { hold: true; digit: number; strip: ButtonColor }
    action: { press: boolean }
  }
  glyphs: {
    view: { keys: Glyph[]; pressed: boolean[] }
    page: { columns: Glyph[][]; downIfEven: boolean }
    answer: { order: Glyph[] }
    action: { key: number }
  }
  mixup: {
    /** The screen may show nothing: it is then an empty string. */
    view: { screen: string; keys: string[]; done: number; rounds: number }
    page: { entries: { screen: string; order: string[] }[] }
    answer: { screen: string; key: string }
    action: { round: number; key: string }
  }
  maze: {
    view: { size: number; pawn: number; exit: number; marks: MazeMark[]; bumps: { cell: number; side: Direction }[] }
    page: { size: number; plans: MazePlan[] }
    answer: { move: Direction }
    action: { move: Direction }
  }
  suspect: {
    view: { face: MonsterFace; color: MonsterColor }
    page: { suspects: { name: string; code: string; face: MonsterFace }[] }
    answer: { name: string; code: string }
    action: { code: string }
  }
  disco: {
    view: { flashes: ButtonColor[]; entered: number; done: number; rounds: number }
    /** One table for each number of strikes: color that flashes, color to press. */
    page: { tables: Record<ButtonColor, ButtonColor>[] }
    answer: { flash: ButtonColor; press: ButtonColor }
    action: { color: ButtonColor } | { restart: true }
  }
  safe: {
    view: { glyph: Glyph; numbers: number; at: number; done: number; rounds: number }
    page: { rows: { glyph: Glyph; numbers: number[] }[]; leftIfEven: boolean }
    answer: { turn: 'left' | 'right'; number: number }
    action: { turn: 'left' | 'right'; number: number }
  }
  cocktail: {
    view: { name: string; levels: number; poured: Pour[]; rounds: number }
    page: { recipes: { name: string; pours: Pour[] }[]; edge: EdgeTest; missing: Bottle; instead: Bottle }
    answer: Pour
    action: Pour
  }
  relay: {
    view: { glyph: Glyph; levers: number; done: number; rounds: number }
    /** Half a page has either the codes, or the patterns and the exception. */
    page: { codes?: RelayCode[]; patterns?: RelayPattern[]; invert?: EdgeTest }
    answer: { up: boolean[] }
    action: { round: number; up: boolean[] }
  }
}

export type Kind = keyof Modules
type PerKind<F extends 'view' | 'page' | 'answer'> = { [K in Kind]: { kind: K } & Record<F, Modules[K][F]> }[Kind]

export type Slot = PerKind<'view'> & { solved: boolean }
/** Half 1 or 2 when somebody else has the rest of the page. */
export type PageRef = { kind: Kind; half?: 1 | 2 }
export type ManualPage = PerKind<'page'> & PageRef
export type Fatal = PerKind<'answer'>

export type Player = { id: string; name: string; color: number; online: boolean; pages?: PageRef[] }
/** The id is "chapter-number" in the story, or else "daily" or "custom". */
export type Level = {
  id: string
  modules: number
  seconds: number
  glitches: number
  hurry: boolean
  split: boolean
  kinds: Kind[]
  fresh?: Kind[]
  date?: string
}
export type Glitch = { kind: 'soot' | 'clock' | 'coffee' | 'swap'; id: number; player?: string; other?: string }
export type Status = { leftMs: number; rate: number; strikes: number; solved: number; total: number }
export type Award = { player: string; kind: 'calm' | 'steady' | 'nervous' | 'lost' | 'fastest'; value: number }
export type Result = {
  level: Level
  won: boolean
  leftMs: number
  lives: number
  solved: number
  total: number
  fatal?: Fatal
  awards: Award[]
}

export type RoomState = {
  type: 'state'
  code: string
  phase: 'lobby' | 'playing' | 'ended'
  you: string
  host: string
  defuser: string
  players: Player[]
  /** The one being played, or the next one. */
  level: Level
  /** Only in the lobby. */
  levels?: Level[]
  /** Bombs defused in a row. */
  streak: number
  status?: Status
  bomb?: { edgework: Edgework; slots: Slot[] }
  manual?: ManualPage[]
  glitch?: Glitch
  result?: Result
}

export type ServerMessage = RoomState | { type: 'gone' }

export type Command =
  | { type: 'leave' | 'start' | 'toLobby' | 'wipe' }
  | { type: 'rename'; name: string }
  | { type: 'setLevel'; level: string; custom?: Level }
  | { type: 'setDefuser'; player: string }
  | { type: 'act'; slot: number; action: Modules[Kind]['action'] }
