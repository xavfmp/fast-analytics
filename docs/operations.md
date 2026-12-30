# Exploitation

**Français** · [English](operations.en.md)

## Sauvegardes

Deux magasins, deux sauvegardes.

**SQLite** (comptes, sites, sessions) : copie à chaud cohérente avec l'outil `sqlite3` :

```bash
docker compose exec app sh -c 'wget -qO- http://127.0.0.1:8080/healthz >/dev/null'   # l'app tourne
docker run --rm -v fastanalytics_fa-data:/data -v "$PWD":/out alpine \
  sh -c 'apk add -q sqlite && sqlite3 /data/meta.db ".backup /out/meta-backup.db"'
```

**ClickHouse** (visites) : commande `BACKUP` vers un disque déclaré dans la configuration serveur, ou copie du volume `ch-data` à froid :

```bash
docker compose stop app clickhouse
docker run --rm -v fastanalytics_ch-data:/v -v "$PWD":/out alpine tar czf /out/ch-data.tgz -C /v .
docker compose start clickhouse app
```

Restauration : l'inverse (volume vide, `tar xzf`, redémarrage). Les cumuls horaires (`rollup_hour`) sont dans la même base : ils sont sauvegardés avec le reste.

## Bases géographiques

Avec `FA_GEO_AUTO_UPDATE=true` l'application télécharge les bases DB-IP Lite (ville, ASN) dans `FA_DATA_DIR` et les rafraîchit chaque mois. Sans accès sortant : placez vous-même `dbip-city-lite-AAAA-MM.mmdb` et `dbip-asn-lite-AAAA-MM.mmdb` dans le dossier `geo/` du volume `fa-data` (le plus récent est utilisé), mettez `FA_GEO_AUTO_UPDATE=false` et redémarrez. Sans base, l'application fonctionne : les champs géographiques restent simplement vides.

## Mot de passe perdu / premier administrateur

```bash
echo -n 'nouveau mot de passe' | docker compose exec -T app fastanalytics reset-password admin@exemple.org
echo -n 'mot de passe' | docker compose exec -T app fastanalytics create-admin admin@exemple.org
```

Le mot de passe est lu sur l'entrée standard (10 à 256 caractères). Un administrateur peut aussi réinitialiser le mot de passe d'un autre compte depuis l'écran Administration.

![Page Administration : lien d'invitation, liste des comptes et création d'un compte](screenshots/administration.fr.webp)

## Derrière un proxy inverse

Sans configuration, l'IP retenue est celle de la connexion TCP et `X-Forwarded-For` est ignoré (il est falsifiable). Derrière un proxy, listez ses adresses :

```
FA_TRUSTED_PROXIES=172.18.0.0/16,10.0.0.5
FA_BASE_URL=https://stats.exemple.org
```

L'en-tête n'est lu que si la connexion vient d'un proxy listé ; on prend alors la première adresse non fiable en remontant la chaîne depuis la droite (X-Real-IP sert de repli). Transmettez `Host` et `X-Forwarded-For` ; terminez TLS au proxy. L'IP ne sert qu'à calculer le condensé du visiteur et la géolocalisation, puis elle est oubliée.

## Page de présentation

Un visiteur sans cookie de session qui ouvre `/` voit une page de présentation indexable ; avec un cookie
de session, il arrive directement dans l'application (qui vit aussi sur `/app`). `/robots.txt` et
`/sitemap.xml` sont générés à partir de `FA_BASE_URL`. Les anciens liens `/#/…` (invitations comprises)
sont redirigés vers `/app#/…` par la page.

Pour proposer une offre en ligne gratuite, définissez `FA_REGISTRATION=open` et `FA_MAX_SITES=5` : la page
affiche alors « Créer un compte » et « Gratuit jusqu'à 5 sites ». Avec `invite` ou `closed`, l'offre
en ligne n'est pas mentionnée.

## Inscription ouverte : confirmation par e-mail

Avec `FA_REGISTRATION=open` et un SMTP configuré, une inscription n'est active qu'après clic sur un lien
envoyé à l'adresse (valable 24 h, usage unique) : le compte n'existe pas avant. Une adresse déjà inscrite
reçoit un simple avis, et la réponse est identique, pour ne pas révéler qui a un compte. Les adresses
jetables courantes (yopmail, mailinator, guerrillamail, 10minutemail…) sont refusées, sous-domaines compris :
la liste est intégrée (`internal/auth/disposable.go`) et ne peut pas tout couvrir. Sans SMTP, l'inscription
ouverte crée le compte immédiatement (toujours avec le refus des adresses jetables). Les inscriptions par
invitation ne demandent pas de confirmation.

## Journaux internes de ClickHouse

ClickHouse écrit par défaut des journaux très volumineux dans ses propres tables `system.*` (`text_log`,
`trace_log`, `metric_log`…) : plusieurs centaines de Mo en quelques heures, bien plus que les données
d'analyse. `clickhouse/logs.xml`, monté par `docker-compose.yml`, les désactive et ne garde que
`system.query_log` pendant 3 jours. Sur une installation existante, supprimez en une fois les tables
devenues inutiles après le redémarrage :

```bash
for t in text_log trace_log processors_profile_log metric_log asynchronous_metric_log part_log \
         query_views_log query_thread_log query_metric_log latency_log error_log \
         opentelemetry_span_log session_log asynchronous_insert_log; do
  docker compose exec -T clickhouse sh -c "clickhouse-client --user \$CLICKHOUSE_USER --password \$CLICKHOUSE_PASSWORD -q 'DROP TABLE IF EXISTS system.$t SYNC'"
done
```

## Santé

`GET /healthz` renvoie `{"status":"ok","dropped":0}` ; `status` devient `degraded` (code HTTP 503) si ClickHouse ne répond plus ; un échec d'insertion est indiqué dans `last_insert_error` ; `dropped` compte les hits perdus parce que le tampon était plein. Le collecteur ne bloque jamais le site mesuré : en cas de panne il jette et compte.

## Limites connues

- **Visiteurs uniques approximatifs** : les uniques sont des estimations HyperLogLog (`uniqCombined64`), erreur de l'ordre de 1 %. Le condensé du visiteur change chaque jour : une même personne venant trois jours différents compte pour trois visiteurs sur une période de plusieurs jours.
- **Fuseaux à décalage de 30 ou 45 minutes** (Inde, Népal…) : les cumuls sont horaires en UTC, les jours d'un tel site sont donc approchés à l'heure entière.
- **Perte au crash** : les hits sont insérés par lots (1 s ou 5 000 lignes) ; un arrêt brutal perd au plus la dernière seconde.
- **Reconnaissance des appareils** : les expressions viennent d'un instantané de Device Detector datant de 2020 ; les appareils récents peuvent être classés « inconnu ». Un navigateur bloquant le script n'est pas compté.
- **Pas de sessions ni de taux de rebond** (choix de conception, pour rester sans cookie).
- **Rétention** : seules les visites brutes expirent après `FA_RETENTION_MONTHS` ; les cumuls horaires restent. La valeur est appliquée à chaque démarrage (un `ALTER TABLE … MODIFY TTL` est exécuté si elle change). Réduire la rétention supprime les visites brutes plus anciennes en arrière-plan.

## Démo publique

Une démo en lecture seule se monte avec un site ordinaire, un lien public et des visites fictives.

1. Dans un compte dédié (pas celui d'un vrai client), créez un site, par exemple `demo.exemple.com`, et notez son numéro (visible dans l'URL du tableau de bord : `#/site/<numéro>`).
2. Dans *Réglages* du site, cliquez sur « Créer un lien public ». Ce lien, de la forme `https://votre-domaine/#/public/<jeton>`, est la démo : il s'ouvre sans compte.
3. Remplissez le site de données :

   ```bash
   script/demo-seed.sh <numéro>
   ```

   Le script génère environ 60 jours de visites fictives (pages, sources, pays, appareils, événements) calculées à partir de l'heure courante. Il **efface d'abord toutes les données du site indiqué** : ne le lancez jamais sur un vrai site.
4. Les données se périment (la vue « Live » se vide en quelques minutes, la courbe s'arrête hier). Relancez le script régulièrement, par exemple toutes les heures avec cron :

   ```cron
   7 * * * * cd /opt/fastanalytics && script/demo-seed.sh <numéro> >/dev/null 2>&1
   ```

Pour afficher un bouton « Voir la démo » sur la page d'accueil, renseignez le lien public dans `.env` : `FA_DEMO_URL=https://votre-domaine/#/public/<jeton>`, puis relancez l'application.

Pour mesurer la fréquentation de la page d'accueil avec l'instance elle-même, créez un site dont le domaine est celui de l'instance, puis renseignez `FA_SELF_SITE=votre-domaine` dans `.env` et relancez l'application. La page d'accueil embarque alors la balise de collecte ; sans cette variable, aucune balise n'est ajoutée.

Les visites fictives restent attachées à ce seul site : elles n'apparaissent dans aucun autre compte. Pour retirer la démo, supprimez le site depuis ses réglages.
