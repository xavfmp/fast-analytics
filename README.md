# fastanalytics

Analytique web auto-hébergée, légère et respectueuse de la vie privée : une alternative simple à Matomo.

*Self-hosted, cookieless web analytics in a single Go binary, backed by ClickHouse. No cookies, no stored IP addresses.*

[![Licence AGPL-3.0](https://img.shields.io/badge/licence-AGPL--3.0-blue)](LICENSE)
[![Image Docker](https://img.shields.io/docker/v/xjulie92400/fastanalytics?label=docker&sort=semver)](https://hub.docker.com/r/xjulie92400/fastanalytics)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.jpg">
  <img alt="Tableau de bord fastanalytics : visiteurs, pages vues, évolution, pages, sources et pays" src="docs/screenshots/dashboard-light.jpg">
</picture>

Essayez-le sans rien installer : [voir la démo en ligne](https://fastanalytics.xj1.fr/#/public/fh4SOAOqpfouk-YPuZhRODWwqCpeYh_P) (données fictives, sans compte), ou utilisez l'offre cloud, **gratuite jusqu'à 5 sites**, sur [fastanalytics.xj1.fr](https://fastanalytics.xj1.fr).

- **Sans cookie, sans stockage navigateur.** L'adresse IP n'est jamais écrite sur disque ; le visiteur est un condensé qui change chaque jour.
- **Script de collecte de moins de 1 Ko**, qui respecte « Do Not Track » et Global Privacy Control.
- **Multi-comptes** : chaque compte gère ses propres sites ; lien public en lecture seule par site ; jetons d'API.
- **Interface moderne** (Svelte, thème clair/sombre, mobile) embarquée dans un seul binaire Go.
- **Géolocalisation locale** (ville, région, pays, FAI) avec DB-IP Lite, détection des navigateurs/systèmes/appareils et des robots, sans service tiers.
- Stockage : **ClickHouse** pour les visites (cumuls horaires par vues matérialisées), **SQLite** pour les comptes et les sites.

![Carte de chaleur des visiteurs par ville](docs/screenshots/map-dark.jpg)

Pas de notion de session ni de taux de rebond : ce sont des mesures qui exigent un identifiant persistant.

## Démarrage

Prérequis : Docker avec Compose.

```bash
docker compose pull && docker compose up -d   # image publiée sur Docker Hub
# ou, pour compiler depuis les sources :
docker compose up -d --build
```

L'image est disponible sur Docker Hub : [`xjulie92400/fastanalytics`](https://hub.docker.com/r/xjulie92400/fastanalytics) (tags `latest` et `0.2.0`). Le code source est sur [GitHub](https://github.com/xavfmp/fast-analytics).

Ouvrez <http://localhost:8080/#/setup> pour créer le premier compte (administrateur), ajoutez un site, puis collez dans le `<head>` de votre page :

```html
<script defer data-domain="exemple.com" src="http://localhost:8080/a.js"></script>
```

Pour un déploiement réel, placez un proxy inverse HTTPS devant l'application, définissez `FA_BASE_URL` et `FA_TRUSTED_PROXIES` (voir [docs/operations.md](docs/operations.md)), et changez `FA_CH_PASSWORD`.

## Configuration

| Variable | Défaut | Rôle |
|---|---|---|
| `FA_LISTEN` | `:8080` | Adresse d'écoute |
| `FA_BASE_URL` | `http://localhost:8080` | URL publique (liens d'invitation, snippet) |
| `FA_DATA_DIR` | `./data` (`/data` en conteneur) | SQLite et bases géographiques |
| `FA_CLICKHOUSE_DSN` | requis | `clickhouse://user:mdp@hôte:9000/base` |
| `FA_TRUSTED_PROXIES` | vide | CIDR/IP des proxys dont on croit `X-Forwarded-For` |
| `FA_REGISTRATION` | `invite` | `invite`, `open` ou `closed` |
| `FA_MAX_SITES` | `0` | nombre maximal de sites par compte (les administrateurs n'ont pas de limite) ; `0` = illimité |
| `FA_DEMO_URL` | vide | Lien d'une démo publique : affiche un bouton « Voir la démo » sur la page d'accueil |
| `FA_RETENTION_MONTHS` | `12` | Rétention des visites brutes (les cumuls horaires sont conservés) |
| `FA_GEO_AUTO_UPDATE` | `true` | Télécharge/rafraîchit les bases DB-IP Lite chaque mois |

Variables du fichier compose : `FA_CH_PASSWORD`, `FA_PUBLISH` (défaut `127.0.0.1:8080`).

## Développement

```bash
docker compose up -d clickhouse            # ClickHouse local sur 127.0.0.1:9000
export GOTOOLCHAIN=local
go vet ./... && go test ./...
FA_TEST_CLICKHOUSE_DSN='clickhouse://fa:fa-dev-password@127.0.0.1:9000/fastanalytics' go test -tags integration ./...
npm --prefix web ci && npm --prefix web test && npm --prefix web run build
go run ./cmd/fastanalytics serve           # UI embarquée depuis web/dist
npm --prefix web run dev                   # ou Vite avec proxy vers :8080
```

## Licence

fastanalytics est distribué sous licence [GNU AGPL-3.0](LICENSE). Si vous proposez une version modifiée comme service en ligne, vous devez en publier le code source.

## Attributions

IP Geolocation by [DB-IP](https://db-ip.com) (licence CC BY 4.0). Détection des appareils : expressions régulières de Matomo Device Detector (LGPL-3.0), voir `internal/enrich/ua/NOTICE`.
