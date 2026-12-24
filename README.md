# Bombz

Un jeu de désamorçage à plusieurs, dans le navigateur. Un joueur voit la bombe, les autres ont le manuel. Parlez vite.

- De 2 à 8 joueurs, sur téléphone ou sur ordinateur, sans compte. On peut l'installer sur l'écran d'accueil comme une application.
- Une bombe en 3D à tourner du doigt : des modules devant et derrière, les piles, le numéro de série et le voyant sur les côtés.
- Dix-huit modules et six chapitres, du tranquille au cauchemar, plus une bombe du jour et des bombes sur mesure.
- Trois versions de chaque module, et un manuel de moins en moins bavard : guidé, puis sans conseils, puis sans noms et avec des pages qui ne servent à rien.
- Des modules capricieux qui se réveillent et qu'il faut calmer en 25 secondes.
- Des pannes en pleine partie : suie, café sur le manuel, chrono en rade, pages échangées.
- Des règles tirées au hasard à chaque partie : impossible d'apprendre le manuel par cœur.
- Le démineur change à chaque manche.

## Lancer le jeu

Il faut Go 1.24 et Node 22 (ou plus récents).

```bash
cd web && npm install && npm run build
cd ../backend && go run ./cmd/server
```

Le jeu est sur <http://localhost:5555>. Pour jouer avec des téléphones du même réseau, ouvre `http://<adresse IP de l'ordinateur>:5555`.

Pour travailler sur l'interface, laisse le serveur tourner et lance `npm run dev` dans `web/` : la page se met à jour à chaque modification.

| Variable | Rôle | Par défaut |
| --- | --- | --- |
| `PORT` | port du serveur | `5555` |
| `STATIC_DIR` | dossier de l'interface compilée | `../web/dist` |

Avec Docker : `docker compose up -d --build`. Pour un serveur à la maison derrière Nginx, voir [DEPLOY_HOME_SERVER.md](DEPLOY_HOME_SERVER.md).

## Vérifier

```bash
cd backend && go vet ./... && go test -race ./...
cd web && npm run check
```

## Organisation

```
backend/
  cmd/server/        démarrage
  internal/game/     les règles, sans réseau : bombe, manuel, un fichier par module ;
                     level.go contient les chapitres, glitch.go le tirage des pannes,
                     grade.go les difficultés et les exceptions, needy.go les modules capricieux
  internal/room/     les salons : joueurs, rôles, chrono, pages distribuées, pannes en cours
  internal/server/   HTTP, WebSocket et fichiers statiques
web/src/
  net/               protocole et connexion
  store.ts           l'état de l'application
  progress.ts        étoiles et bombe du jour, gardées dans le navigateur
  sound.ts           les sons, tous synthétisés
  screens/           un fichier par écran
  bomb/              la bombe en 3D (CSS, sans moteur 3D)
  modules/           un fichier par module : aperçu, module ouvert, page du manuel ;
                     page.tsx contient ce que les pages ont en commun
```

Trois principes :

- **Le serveur décide de tout.** Le démineur ne reçoit jamais le manuel, les experts ne reçoivent jamais la bombe.
- **Les règles sont des données.** Le serveur résout la bombe avec ces données, l'interface les met en phrases. Le manuel ne peut donc pas contredire la bombe.
- **Rien ne tourne pour rien.** Le serveur n'envoie un message que si quelque chose change, et l'interface ne redessine que les chiffres du chrono.

### Ajouter un module

1. `backend/internal/game/` : un fichier avec sa page de manuel et le type `Module`, réglé pour les trois difficultés (`grade.of(facile, corsé, infernal)`), puis une ligne dans `module.go`, `manual.go` et un panier de `level.go`.
2. `web/src/net/protocol.ts` : la forme de ses données.
3. `web/src/modules/` : un fichier avec ses dessins et ses textes, puis une ligne dans `registry.ts`. TypeScript signale ce qui manque.
