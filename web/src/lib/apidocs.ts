import { tk } from './i18n';

export interface Endpoint {
  method: 'GET' | 'POST' | 'PATCH' | 'DELETE';
  path: string;
  title: string;
  desc: string;
  /** example query string (without "?") */
  query?: string;
  /** example JSON request body */
  body?: string;
  /** example response, trimmed */
  response?: string;
  group?: 'sites' | 'stats';
}

export const DIMENSIONS: { name: string; desc: string }[] = [
  { name: 'path', desc: tk('Page visitée (ex. /blog/article).') },
  { name: 'referrer', desc: tk('Domaine d’origine du visiteur (ex. google.com). Vide : accès direct ou inconnu.') },
  { name: 'country', desc: tk('Pays, code ISO 3166-1 à deux lettres (FR, BE…).') },
  { name: 'region', desc: tk('Région ou subdivision, en anglais (Brittany, Normandy…).') },
  { name: 'city', desc: tk('Ville, en anglais.') },
  { name: 'asn', desc: tk('Numéro du fournisseur d’accès (AS). 0 : inconnu.') },
  { name: 'browser', desc: tk('Navigateur (Chrome, Firefox, Safari…).') },
  { name: 'os', desc: tk('Système d’exploitation (Windows, Android, iOS…).') },
  { name: 'device_type', desc: tk('Type d’appareil : desktop, mobile, tablet, tv ou other.') },
  { name: 'utm_source', desc: tk('Paramètre utm_source du lien d’arrivée.') },
  { name: 'utm_medium', desc: tk('Paramètre utm_medium du lien d’arrivée.') },
  { name: 'utm_campaign', desc: tk('Paramètre utm_campaign du lien d’arrivée.') },
];

export const ENDPOINTS: Endpoint[] = [
  {
    group: 'sites', method: 'GET', path: '/api/sites', title: tk('Lister vos sites'),
    desc: tk('Les sites de votre compte. Le champ public_token n’apparaît que si le lien public est activé.'),
    response: '[{"id":1,"owner_id":1,"domain":"exemple.fr","timezone":"Europe/Paris"}]',
  },
  {
    group: 'sites', method: 'GET', path: '/api/sites/{id}', title: tk('Lire un site'), desc: tk('Un seul site, même format que la liste.'),
  },
  {
    group: 'sites', method: 'POST', path: '/api/sites', title: tk('Créer un site'),
    desc: tk('domain : nom d’hôte seul, sans https:// ni chemin. timezone est facultatif (UTC par défaut). Répond 201, ou 409 si le domaine existe déjà.'),
    body: '{"domain":"exemple.fr","timezone":"Europe/Paris"}',
  },
  {
    group: 'sites', method: 'PATCH', path: '/api/sites/{id}', title: tk('Modifier un site'),
    desc: tk('Envoyez seulement les champs à changer : domain et/ou timezone.'), body: '{"timezone":"Europe/Brussels"}',
  },
  {
    group: 'sites', method: 'DELETE', path: '/api/sites/{id}', title: tk('Supprimer un site'),
    desc: tk('Supprime le site et toutes ses statistiques. Irréversible. Répond 204.'),
  },
  {
    group: 'sites', method: 'POST', path: '/api/sites/{id}/share', title: tk('Activer le lien public'),
    desc: tk('Génère un jeton de lecture seule. Un nouvel appel le remplace, et l’ancien lien cesse de fonctionner. Le tableau de bord public est alors sur /#/public/{public_token}.'),
    response: '{"public_token":"…"}',
  },
  {
    group: 'sites', method: 'DELETE', path: '/api/sites/{id}/share', title: tk('Désactiver le lien public'), desc: tk('Répond 204.'),
  },
  {
    group: 'stats', method: 'GET', path: '/api/stats/summary', query: 'site=1&from=2026-12-01T00:00:00Z&to=2026-12-20T00:00:00Z',
    title: tk('Résumé et courbe'),
    desc: tk('Totaux de la période, série temporelle sans trou, et totaux de la période précédente de même durée (pour calculer les évolutions).'),
    response: '{"visitors":727,"views":7738,"timezone":"Europe/Paris","previous":{"visitors":400,"views":8259},"series":[{"t":"2026-12-01T00:00:00+01:00","visitors":31,"views":310}]}',
  },
  {
    group: 'stats', method: 'GET', path: '/api/stats/breakdown', query: 'site=1&dim=country&limit=5',
    title: tk('Classement par dimension'),
    desc: tk('Les valeurs les plus fréquentes d’une dimension (dim, obligatoire), triées par visiteurs. limit : de 1 à 500, 10 par défaut. Une valeur vide désigne les visites sans cette information.'),
    response: '[{"value":"FR","visitors":492,"views":5120},{"value":"BE","visitors":15,"views":131}]',
  },
  {
    group: 'stats', method: 'GET', path: '/api/stats/cities', query: 'site=1&limit=100',
    title: tk('Villes avec coordonnées'),
    desc: tk('Les villes des visiteurs avec latitude et longitude (précision d’environ 1 km), pour dessiner une carte. Seules les visites enregistrées depuis l’ajout des coordonnées y figurent. limit : de 1 à 500, 100 par défaut.'),
    response: '[{"country":"FR","city":"Lille","lat":50.63,"lon":3.06,"visitors":170,"views":1450}]',
  },
  {
    group: 'stats', method: 'GET', path: '/api/stats/realtime', query: 'site=1', title: tk('Visiteurs en ce moment'),
    desc: tk('Nombre de visiteurs distincts des 5 dernières minutes. Ignore from, to et filters.'), response: '{"visitors":13}',
  },
  {
    group: 'stats', method: 'GET', path: '/api/stats/live', query: 'site=1', title: tk('Activité récente'),
    desc: tk('Ce qu’affiche l’onglet Live : visiteurs en ligne, pages vues par minute sur 30 minutes, les 30 dernières visites (sans identifiant de visiteur) et les pages et pays du moment. Mis en cache 2 secondes côté serveur.'),
    response: '{"online":13,"per_minute":[{"t":"2026-12-20T12:08:00Z","views":4}],"recent":[{"t":"…","path":"/","country":"FR","city":"Lille","lat":50.63,"lon":3.06}],"top_pages":[…],"top_countries":[…]}',
  },
  {
    group: 'stats', method: 'GET', path: '/api/stats/bots', query: 'site=1&from=2026-12-01T00:00:00Z&to=2026-12-20T00:00:00Z',
    title: tk('Robots détectés'),
    desc: tk('Les robots reconnus pendant la période (moteurs de recherche, IA, SEO, scanners, outils…), du plus actif au moins actif, avec leur catégorie (search, ai, seo, social, scanner, monitor, feed, tool, datacenter, other, unknown). Ils n’entrent dans aucune autre statistique. Seuls les robots qui exécutent le script de suivi ou chargent le pixel sont visibles. Ignore filters.'),
    response: '[{"bot":"Googlebot","category":"search","hits":412,"as_org":"Google LLC","user_agent":"Mozilla/5.0 (compatible; Googlebot/2.1; …)","first_seen":"2026-12-01T03:12:00Z","last_seen":"2026-12-20T09:41:00Z"}]',
  },
];

/** A copy-pasteable curl command for an endpoint. $TOKEN is left for the reader's shell. */
export function curlExample(base: string, e: Endpoint): string {
  const url = `${base}${e.path}${e.query ? '?' + e.query : ''}`;
  const parts = ['curl'];
  if (e.method !== 'GET') parts.push(`-X ${e.method}`);
  parts.push("-H 'Authorization: Bearer $TOKEN'");
  if (e.body) parts.push("-H 'Content-Type: application/json'", `-d '${e.body}'`);
  parts.push(`'${url}'`);
  return parts.join(' ');
}
