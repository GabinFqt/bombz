import { closeLayer } from '../store'
import { BigButton, Face, Strikes } from '../ui/bits'

const Book = () => (
  <svg viewBox="0 0 60 60" aria-hidden="true">
    <path d="M30 14C22 7 12 8 5 10v38c7-2 17-3 25 4 8-7 18-6 25-4V10c-7-2-17-3-25 4z" fill="#fff" stroke="#1b1b22" stroke-width="4" stroke-linejoin="round" />
    <path d="M30 14v38M12 20c4-1 8 0 11 2M12 30c4-1 8 0 11 2M48 20c-4-1-8 0-11 2M48 30c-4-1-8 0-11 2" stroke="#1b1b22" stroke-width="3" fill="none" stroke-linecap="round" />
  </svg>
)

/** The whole game on one page, shown the first time one plays. */
export const Guide = () => (
  <main class="layer guide">
    <h1>Comment on joue</h1>
    <ol>
      <li class="is-yellow">
        <Face color="#1b1b22" mood="up" />
        <div><h2>Le démineur voit la bombe</h2><p>Il la tourne du doigt, touche un module pour l’ouvrir, et décrit tout : couleurs, dessins, mots.</p></div>
      </li>
      <li class="is-blue">
        <Book />
        <div><h2>Les experts ont le manuel</h2><p>Ils ne voient pas la bombe. Ils posent des questions, trouvent la règle et disent quoi faire.</p></div>
      </li>
      <li class="is-red">
        <Strikes count={3} max={3} />
        <div><h2>Trois erreurs et tout saute</h2><p>Parfois moins ! Pareil si le chrono arrive à zéro. Les règles changent à chaque partie : rien à apprendre par cœur.</p></div>
      </li>
    </ol>
    <p class="secret">Une seule interdiction : regarder l’écran des autres.</p>
    <BigButton onClick={closeLayer}>C’est compris</BigButton>
  </main>
)
