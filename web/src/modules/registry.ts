import type { JSX } from 'preact'
import type { Kind, Modules, Note } from '../net/protocol'
import { button } from './button'
import { cocktail } from './cocktail'
import { disco } from './disco'
import { glyphs } from './glyphs'
import { maze } from './maze'
import { mixup } from './mixup'
import { moles } from './moles'
import { morse } from './morse'
import { phone } from './phone'
import { pipes } from './pipes'
import { pizza } from './pizza'
import { relay } from './relay'
import { safe } from './safe'
import { scale } from './scale'
import { suspect } from './suspect'
import { twister } from './twister'
import { weather } from './weather'
import { wires } from './wires'

/** Everything the client needs to know about one kind of module. */
export type ModuleUI<K extends Kind> = {
  /** Shown under the module, as long as the manual is a guided one. */
  hint: string
  /** The small picture on the bomb. */
  Mini: (props: { view: Modules[K]['view'] }) => JSX.Element
  /** The full-size module, facing the defuser. */
  Panel: (props: { view: Modules[K]['view']; act: (action: Modules[K]['action']) => void }) => JSX.Element
  /** The manual page, for experts. */
  Page: (props: { page: Modules[K]['page'] }) => JSX.Element
  /** What an exception changes, for the modules that have some. It has to make sense away from the page too. */
  note?: (note: Note) => string
  /** What should have been done, told after an explosion. */
  explain: (answer: Modules[K]['answer']) => string
}

/** To add a module: write its file here, and its rules in backend/internal/game. */
export const modules: { [K in Kind]: ModuleUI<K> } = {
  wires, button, glyphs, suspect, moles, scale, weather,
  mixup, maze, safe, relay, pizza, phone, pipes,
  disco, cocktail, morse, twister,
}
