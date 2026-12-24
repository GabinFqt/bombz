// Messages exchanged with the server. Mirrors backend/internal/room/view.go and
// the module views and manual pages of backend/internal/game.

export type EdgeTest = 'manyBatteries' | 'fewBatteries' | 'serialEven' | 'serialOdd' | 'lightOn' | 'lightOff'
export type Edgework = { serial: string; batteries: number; light: boolean }

export type WireColor = 'red' | 'white' | 'blue' | 'yellow' | 'black'
export type WireRule = {
  test: 'none' | 'many' | 'first' | 'last' | 'else'
  color?: WireColor
  /** A second condition, on harder bombs. */
  also?: 'none' | 'many' | 'first' | 'last'
  alsoColor?: WireColor
  edge?: EdgeTest
  /** Position counted from 1, or 0 for the last wire (of cutColor, if set). */
  cut: number
  cutColor?: WireColor
}

export type ButtonColor = 'red' | 'blue' | 'yellow' | 'white'
export type ButtonRule = { label?: string; color?: ButtonColor; edge?: EdgeTest; hold: boolean }

export type Doodle =
  | 'cyclops' | 'spiral' | 'cactus' | 'fish' | 'tongue' | 'fork'
  | 'ghost' | 'umbrella' | 'snail' | 'crown' | 'mustache' | 'ufo'
/** Harder bombs mix each doodle up with its look-alike. */
export type Glyph = Doodle | `${Doodle}2`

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
  extra: 'none' | 'monocle' | 'scar' | 'tie'
}
export type MonsterColor = 'green' | 'purple' | 'orange' | 'pink'

export type Bottle = 'grenadine' | 'pineapple' | 'mint' | 'coconut'
export type Pour = { bottle: Bottle; level: number }

export type RelayCode = { glyph: Glyph; name: string }
export type RelayPattern = { name: string; up: boolean[] }

export type MoleThing = 'helmet' | 'crown' | 'mohawk' | 'glasses' | 'bow' | 'mustache'
export type WeatherIcon = 'sun' | 'cloud' | 'rain' | 'storm' | 'snow' | 'wind'
export type Topping = 'olive' | 'mushroom' | 'pepperoni' | 'pineapple' | 'anchovy'
export type PipeTile = 'straight' | 'bend'

/** An exception to the rules of a page, if the bomb has something on its sides. */
export type Note = { edge: EdgeTest } & (
  | { effect: 'backwards' | 'invert' }
  | { effect: 'swap'; from: string; to: string }
  | { effect: 'heavier'; from: string; kilos: number }
)

/** For each kind of module: what the defuser sees, the manual page, the answer. */
export type Modules = {
  wires: {
    view: { colors: WireColor[]; cut: boolean[] }
    page: Record<string, WireRule[]>
    answer: { wire: number; color: WireColor }
    action: { wire: number }
  }
  button: {
    view: { label: string; color: ButtonColor; pressed: boolean; strip?: ButtonColor; done: number; rounds: number }
    /** With two release tables, the second one is for when the edge test does not hold. */
    page: { rules: ButtonRule[]; release: Record<ButtonColor, number>[]; edge?: EdgeTest }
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
    /** One table for each number of strikes, or each round: color that flashes, color to press. */
    page: { tables: Record<ButtonColor, ButtonColor>[]; byRound: boolean }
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
    /** The flow is the time to fill a level, in milliseconds. */
    view: { name: string; levels: number; flow: number; poured: Pour[]; rounds: number }
    page: { recipes: { name: string; pours: Pour[] }[] }
    answer: Pour
    action: Pour
  }
  relay: {
    view: { glyph: Glyph; levers: number; done: number; rounds: number }
    /** Half a page has either the codes or the patterns. */
    page: { codes?: RelayCode[]; patterns?: RelayPattern[] }
    answer: { up: boolean[] }
    action: { round: number; up: boolean[] }
  }
  moles: {
    /** The pace is the time between two moles, in milliseconds. */
    view: { holes: number; moles: { hole: number; outfit: MoleThing[] }[]; hit: boolean[]; goal: number; pace: number }
    page: { hit: MoleThing[][]; spare: MoleThing[][] }
    answer: { hit: MoleThing[][] }
    action: { mole: number }
  }
  scale: {
    view: { left: string[]; choices: string[]; count: number }
    page: { weights: { name: string; kilos: number }[] }
    answer: { objects: string[] }
    action: { objects: string[] }
  }
  weather: {
    view: { city: string; times: number }
    /** From the morning on. The phrase is one of the four for that icon. */
    page: { cities: { name: string; times: { icon: WeatherIcon; phrase: 0 | 1 | 2 | 3 }[] }[] }
    answer: { icons: WeatherIcon[] }
    action: { icons: WeatherIcon[] }
  }
  pizza: {
    view: { face: MonsterFace; color: MonsterColor; done: number; rounds: number }
    /** For each value of a feature, the topping of one slice. */
    page: { tables: { slice: number; feature: keyof MonsterFace; toppings: Record<string, Topping> }[] }
    answer: { slices: Topping[] }
    action: { round: number; slices: Topping[] }
  }
  phone: {
    view: { caller: string; call: number; answered: boolean; digits: number }
    page: { callers: { name: string; number?: string }[] }
    answer: { caller: string; number: string; answered: boolean }
    action: { call: number; pick: 'answer' | 'reject' } | { number: string }
  }
  pipes: {
    /** Valves are in front of a row, on the left; there is one outlet on the right of each row. */
    view: { valves: { color: ButtonColor; row: number }[]; outlets: Glyph[]; tiles: PipeTile[]; turns: number[] }
    page: { routes: { color: ButtonColor; even: Glyph; odd: Glyph }[] }
    answer: { routes: Partial<Record<ButtonColor, Glyph>> }
    action: { turns: number[] }
  }
  morse: {
    /** For each digit, whether each flash is long. The tempo is in percents. */
    view: { signals: boolean[][]; tempo: number; count: boolean }
    page: { codes: { signal: boolean[]; digit: number }[] }
    answer: { code: string }
    action: { code: string }
  }
  twister: {
    /** The missing word is written … in the text. */
    view: { text: string; choices: string[]; done: number; rounds: number }
    page: { phrases: { text: string; word: string }[] }
    answer: { text: string; word: string }
    action: { round: number; word: string }
  }
}

export type Kind = keyof Modules
type PerKind<F extends 'view' | 'page' | 'answer'> = { [K in Kind]: { kind: K } & Record<F, Modules[K][F]> }[Kind]

export type Slot = PerKind<'view'> & { solved: boolean }

export type BabyWant = 'bottle' | 'teddy' | 'rattle' | 'diaper'
/** Modules that are never solved, but wake up now and then. */
export type NeedyKind = 'cooker' | 'baby'
export type Needy = {
  kind: NeedyKind
  awake: boolean
  /** Before it loses patience, if it is awake. */
  leftMs?: number
  cry?: string
}

export type NotesPage = { [K in Kind]?: Note[] }
/** Half 1 or 2 when somebody else has the rest of the page. In a blind manual, pages have a number but no name. */
export type PageRef = { kind: Kind | 'baby' | 'notes'; half?: 1 | 2; number?: number }
export type ManualPage = (
  | (PerKind<'page'> & { notes?: Note[] })
  | { kind: 'baby'; page: { wants: Record<string, BabyWant> } }
  | { kind: 'notes'; page: NotesPage }
) & Omit<PageRef, 'kind'>
export type Fatal = PerKind<'answer'> | { kind: 'cooker'; answer: unknown } | { kind: 'baby'; answer: { cry: string; want: BabyWant } }

export type Player = { id: string; name: string; color: number; online: boolean; pages?: PageRef[] }
/** With advice, with only the rules, or with nameless and useless pages. */
export type ManualStyle = 'guided' | 'bare' | 'blind'
/** The id is "chapter-number" in the story, or else "daily" or "custom". */
export type Level = {
  id: string
  modules: number
  seconds: number
  glitches: number
  needies: number
  /** How many mistakes blow the bomb up. */
  strikes: number
  /** How hard the modules are, from 1 to 3. */
  grade: number
  manual: ManualStyle
  hurry: boolean
  split: boolean
  kinds: Kind[]
  fresh?: Kind[]
  date?: string
}
export type Glitch = { kind: 'soot' | 'clock' | 'coffee' | 'swap'; id: number; player?: string; other?: string }
export type Status = { leftMs: number; rate: number; strikes: number; max: number; solved: number; total: number }
export type Award = { player: string; kind: 'calm' | 'steady' | 'nervous' | 'lost' | 'fastest'; value: number }
export type Result = {
  level: Level
  won: boolean
  leftMs: number
  strikes: number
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
  bomb?: { edgework: Edgework; slots: Slot[]; needies: Needy[] }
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
  | { type: 'tend'; needy: number; gift: string }
  | { type: 'act'; slot: number; action: Modules[Kind]['action'] }
