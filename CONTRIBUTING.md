# Contribuer

Merci de votre intérêt. Le projet reste volontairement petit : un binaire Go, une interface Svelte embarquée, ClickHouse pour les visites et SQLite pour les comptes.

## Avant de commencer

- **Une question, une idée** : ouvrez une [discussion](https://github.com/xavfmp/fast-analytics/discussions).
- **Un bug** : ouvrez un [ticket](https://github.com/xavfmp/fast-analytics/issues) avec la version utilisée et les étapes pour le reproduire.
- **Un changement important** : discutez-en d'abord, pour éviter un travail que je ne pourrais pas intégrer.
- **Hors périmètre** : tout ce qui demande un cookie, un identifiant persistant ou le stockage d'adresses IP (sessions, taux de rebond, suivi d'un visiteur d'un jour à l'autre).

## Environnement de développement

Voir la section « Développement » du [README](README.md) : ClickHouse local avec Docker Compose, puis `go vet ./... && go test ./...` et `npm --prefix web test`.

## Proposer une modification

1. Créez une branche à partir de `main`.
2. Écrivez d'abord le test, vérifiez qu'il échoue, puis le code.
3. Lancez `go vet ./...`, `go test ./...`, `npm --prefix web test` et `npm --prefix web run check`.
4. Messages de commit courts, à l'impératif et en minuscules (`add a demo button`).
5. Ouvrez une pull request qui explique le problème résolu, pas seulement le code modifié.

## Licence

En contribuant, vous acceptez que votre code soit publié sous [AGPL-3.0](LICENSE).
