# fastanalytics

**Français** · [English](README.en.md)

Analytique web auto-hébergée, légère et respectueuse de la vie privée : une alternative simple à Matomo.

*Self-hosted, cookieless web analytics in a single Go binary, backed by ClickHouse. No cookies, no stored IP addresses.*

[![Licence AGPL-3.0](https://img.shields.io/badge/licence-AGPL--3.0-blue)](LICENSE)
[![Image Docker](https://img.shields.io/docker/v/xjulie92400/fastanalytics?label=docker&sort=semver)](https://hub.docker.com/r/xjulie92400/fastanalytics)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.jpg">
  <img alt="Tableau de bord fastanalytics : visiteurs, pages vues, évolution, pages, sources et pays" src="docs/screenshots/dashboard-light.jpg">
</picture>

Essayez-le sans rien installer : [voir la démo en ligne](https://fastanalytics.xj1.fr/#/public/brEYqN9aAmPZIaP55Swld9Vx8d5A31Nv) (statistiques réelles d'un site en production, lecture seule, sans compte), ou utilisez l'offre cloud, **gratuite jusqu'à 5 sites**, sur [fastanalytics.xj1.fr](https://fastanalytics.xj1.fr).

- **Sans cookie, sans stockage navigateur.** L'adresse IP n'est jamais écrite sur disque ; le visiteur est un condensé qui change chaque jour.
- **Script de collecte de moins de 1 Ko**, qui respecte « Do Not Track » et Global Privacy Control.
- **Multi-comptes** : chaque compte gère ses propres sites ; lien public en lecture seule par site ; jetons d'API.
- **Interface moderne** (Svelte, thème clair/sombre, mobile) embarquée dans un seul binaire Go.
- **Français et anglais** : interface, documentation de l'API, e-mails et page d'accueil (`/` en anglais par défaut et en français si le navigateur le demande, `/fr` et `/en` pour forcer la langue, avec `hreflang` et sitemap). La langue suit le navigateur et se change depuis l'en-tête.
- **Géolocalisation locale** (ville, région, pays, FAI) avec DB-IP Lite, détection des navigateurs/systèmes/appareils et des robots, sans service tiers.
- **Onglet Robots** : les robots identifiés (Googlebot, Bingbot, GPTBot, ChatGPT-User, Meta AI, Censys, Shodan, SEO, réseaux sociaux, outils…) sont comptés à part, par nom et catégorie, sans aucune adresse IP, et exclus des statistiques de visiteurs. Seuls ceux qui exécutent le script ou chargent le pixel sont visibles.
- Stockage : **ClickHouse** pour les visites (cumuls horaires par vues matérialisées), **SQLite** pour les comptes et les sites.

![Onglet Live : visites en temps réel, carte, pages en cours et pays](docs/screenshots/live.gif)

![Carte de chaleur des visiteurs par ville](docs/screenshots/map-dark.jpg)

Pas de notion de session ni de taux de rebond : ce sont des mesures qui exigent un identifiant persistant.

## Pourquoi pas Plausible, Umami ou Matomo ?

Ces trois projets sont très bons. fastanalytics vise un créneau précis : un outil minimal, rapide, avec peu de pièces à faire tourner.

| | fastanalytics | Plausible CE | Umami | Matomo |
|---|---|---|---|---|
| Licence | AGPL-3.0 | AGPL-3.0 | MIT | GPL-3.0 |
| Cookies | aucun | aucun | aucun | oui, sauf configuration |
| Script de collecte | **589 octets** | ~1 Ko | ~2 Ko | ~20 Ko |
| Composants à héberger | 1 binaire Go + ClickHouse (SQLite embarqué) | app Elixir + PostgreSQL + ClickHouse | app Node + PostgreSQL | PHP + MySQL/MariaDB |
| Sessions, taux de rebond | non, par choix | oui | oui | oui |
| Fonctions avancées (entonnoirs, objectifs, e-commerce…) | non | en partie | en partie | oui, très complet |

Les valeurs des autres projets sont approximatives et peuvent évoluer : vérifiez leur documentation. Si vous avez besoin d'entonnoirs, d'objectifs ou de suivi e-commerce, Matomo ou Plausible conviennent mieux. Si vous voulez un tableau de bord rapide, sans cookie, qui se déploie en deux conteneurs, c'est ici.

## Démarrage

Prérequis : Docker avec Compose, et Git.

```bash
git clone https://github.com/xavfmp/fast-analytics.git fastanalytics && cd fastanalytics
docker compose pull && docker compose up -d   # image publiée sur Docker Hub
# ou, pour compiler depuis les sources :
docker compose up -d --build
```

L'image est disponible sur Docker Hub : [`xjulie92400/fastanalytics`](https://hub.docker.com/r/xjulie92400/fastanalytics) (tags `latest` et `0.7.0`, une version par release). Le code source est sur [GitHub](https://github.com/xavfmp/fast-analytics).

Ouvrez <http://localhost:8080/#/setup> pour créer le premier compte (administrateur), ajoutez un site, puis collez dans le `<head>` de votre page :

```html
<script defer data-domain="exemple.com" src="http://localhost:8080/a.js"></script>
```

![Création du premier compte : adresse e-mail et mot de passe de l'administrateur](docs/screenshots/setup.fr.webp)

![Réglages d'un site : domaine, fuseau horaire, script à copier et lien public en lecture seule](docs/screenshots/site-settings.fr.webp)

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
| `FA_LANDING` | `true` | `false` pour ne pas servir la page d'accueil : `/` ouvre directement l'application (connexion), sans indexation par les moteurs de recherche |
| `FA_LEGAL_NAME` | vide | Éditeur de l'instance : active la page de mentions légales (`/legal`, `/fr/legal`, `/en/legal`), liée depuis la page d'accueil. Complétez avec `FA_LEGAL_PUBLISHER` (directeur de la publication, défaut : l'éditeur), `FA_LEGAL_ADDRESS`, `FA_LEGAL_EMAIL`, `FA_LEGAL_HOST` (hébergeur) et `FA_LEGAL_INDIVIDUAL=true` (particulier : indique que l'identité est communiquée à l'hébergeur) |
| `FA_DEMO_URL` | vide | Lien d'une démo publique : affiche un bouton « Voir la démo » sur la page d'accueil |
| `FA_SELF_SITE` | vide | Nom d'hôte d'un site de cette instance (ex. `stats.example.org`) : ajoute la balise de collecte à la page d'accueil pour mesurer sa fréquentation |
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

Contours des pays : [Natural Earth](https://www.naturalearthdata.com) (domaine public) via [world-atlas](https://github.com/topojson/world-atlas) (ISC), simplifiés. IP Geolocation by [DB-IP](https://db-ip.com) (licence CC BY 4.0). Détection des appareils : expressions régulières de Matomo Device Detector (LGPL-3.0), voir `internal/enrich/ua/NOTICE`.
