<script lang="ts">
  import CopyButton from '../components/CopyButton.svelte';
  import { DIMENSIONS, ENDPOINTS, curlExample, type Endpoint } from '../lib/apidocs';

  const base = location.origin;
  const groups: { id: 'sites' | 'stats'; title: string; intro: string }[] = [
    { id: 'stats', title: 'Statistiques', intro: 'Lecture seule. Toutes acceptent le paramètre site (identifiant du site) et, sauf realtime et live, les paramètres de période et de filtre décrits plus haut.' },
    { id: 'sites', title: 'Sites', intro: 'Gestion de vos sites. L’identifiant {id} est celui renvoyé par la liste ; vous pouvez aussi le lire dans l’adresse du tableau de bord (#/site/1).' },
  ];
  const of = (g: string) => ENDPOINTS.filter((e) => e.group === g);
  const exampleToken = '$TOKEN';
  const quick = `curl -H 'Authorization: Bearer ${exampleToken}' '${base}/api/sites'`;
</script>

<div class="doc">
  <header>
    <a class="back muted" href="#/account">← Compte</a>
    <h1>API</h1>
    <p class="lead muted">Lisez vos statistiques et gérez vos sites depuis un script, un tableau de bord maison ou une tâche planifiée.</p>
  </header>

  <nav class="toc card" aria-label="Sommaire">
    <a href="#/api" onclick={(e) => { e.preventDefault(); document.getElementById('auth')?.scrollIntoView({ behavior: 'smooth' }); }}>Authentification</a>
    <a href="#/api" onclick={(e) => { e.preventDefault(); document.getElementById('conv')?.scrollIntoView({ behavior: 'smooth' }); }}>Périodes et filtres</a>
    <a href="#/api" onclick={(e) => { e.preventDefault(); document.getElementById('stats')?.scrollIntoView({ behavior: 'smooth' }); }}>Statistiques</a>
    <a href="#/api" onclick={(e) => { e.preventDefault(); document.getElementById('sites')?.scrollIntoView({ behavior: 'smooth' }); }}>Sites</a>
    <a href="#/api" onclick={(e) => { e.preventDefault(); document.getElementById('public')?.scrollIntoView({ behavior: 'smooth' }); }}>Lien public</a>
    <a href="#/api" onclick={(e) => { e.preventDefault(); document.getElementById('err')?.scrollIntoView({ behavior: 'smooth' }); }}>Erreurs</a>
  </nav>

  <section id="auth" class="card box">
    <h2>Authentification</h2>
    <p>Créez un jeton dans <a href="#/account">votre compte</a>, puis envoyez-le dans l’en-tête <code>Authorization</code>. Le jeton n’est affiché qu’une fois : gardez-le dans un gestionnaire de mots de passe ou une variable d’environnement.</p>
    <pre class="pre">{quick}</pre>
    <CopyButton text={quick} label="Copier l’exemple" />
    <ul class="notes">
      <li>Un jeton a les mêmes droits que votre compte : il voit vos sites et peut les modifier. Révoquez-le dans le compte s’il est exposé.</li>
      <li>Avec un jeton, les requêtes d’écriture n’ont pas besoin d’en-tête supplémentaire.</li>
      <li>Les réponses sont en JSON. Les dates sont au format RFC 3339 (<code>2026-12-20T12:00:00Z</code>).</li>
    </ul>
  </section>

  <section id="conv" class="card box">
    <h2>Périodes et filtres</h2>
    <p>Ces paramètres de requête s’appliquent à <code>summary</code>, <code>breakdown</code> et <code>cities</code>.</p>
    <div class="scroll"><table class="table">
      <thead><tr><th>Paramètre</th><th>Rôle</th></tr></thead>
      <tbody>
        <tr><td><code>site</code></td><td>Identifiant du site. Obligatoire.</td></tr>
        <tr><td><code>from</code>, <code>to</code></td><td>Début (inclus) et fin (exclue) de la période, en UTC. Par défaut : les 30 derniers jours. Maximum 5 ans.</td></tr>
        <tr><td><code>interval</code></td><td><code>15min</code>, <code>hour</code>, <code>day</code>, <code>week</code> ou <code>month</code> pour la courbe de <code>summary</code>. Par défaut <code>hour</code> sur 48 h ou moins, sinon <code>day</code>. La courbe est limitée à 2 000 points, soit une vingtaine de jours au plus en <code>15min</code>.</td></tr>
        <tr><td><code>filters</code></td><td>Restreint les statistiques : <code>dimension:valeur</code> séparés par des virgules, la valeur étant encodée pour une URL. Exemple : <code>country:FR,path:%2Fblog</code>. 10 filtres au plus, un par dimension.</td></tr>
      </tbody>
    </table></div>
    <p>Les statistiques sont calculées dans le fuseau horaire du site. Un <strong>visiteur</strong> est un identifiant anonyme qui change chaque jour (UTC) : une personne qui revient le lendemain compte comme un nouveau visiteur, ce qui est le prix de l’absence de cookie. Une <strong>vue</strong> est une page vue.</p>
    <h3>Dimensions</h3>
    <p>Utilisables dans <code>dim</code> (classement) et comme clé de filtre.</p>
    <div class="scroll"><table class="table">
      <thead><tr><th>Nom</th><th>Contenu</th></tr></thead>
      <tbody>{#each DIMENSIONS as d (d.name)}<tr><td><code>{d.name}</code></td><td>{d.desc}</td></tr>{/each}</tbody>
    </table></div>
  </section>

  {#each groups as g (g.id)}
    <section id={g.id} class="group">
      <h2 class="gt">{g.title}</h2>
      <p class="muted gi">{g.intro}</p>
      {#each of(g.id) as e (e.method + e.path)}
        {@render endpoint(e)}
      {/each}
    </section>
  {/each}

  <section id="public" class="card box">
    <h2>Lien public</h2>
    <p>Quand le lien public d’un site est activé, ses statistiques sont lisibles <strong>sans jeton</strong>, en lecture seule, à l’adresse :</p>
    <pre class="pre">{base}/api/public/{'{public_token}'}/stats/summary</pre>
    <p>Les routes <code>summary</code>, <code>breakdown</code>, <code>cities</code>, <code>realtime</code> et <code>live</code> sont disponibles sous ce préfixe, sans le paramètre <code>site</code>. <code>/api/public/{'{public_token}'}/site</code> renvoie le domaine et le fuseau horaire. Désactiver le lien coupe aussitôt cet accès.</p>
  </section>

  <section id="err" class="card box">
    <h2>Erreurs</h2>
    <p>Une erreur renvoie un code HTTP et un corps JSON <code>{'{"error":"message"}'}</code>.</p>
    <div class="scroll"><table class="table">
      <thead><tr><th>Code</th><th>Signification</th></tr></thead>
      <tbody>
        <tr><td><code>400</code></td><td>Paramètre invalide : période incohérente, dimension inconnue, filtre mal formé, <code>limit</code> hors de 1 à 500…</td></tr>
        <tr><td><code>401</code></td><td>Jeton absent, mal formé ou révoqué.</td></tr>
        <tr><td><code>404</code></td><td>Site introuvable, ou qui n’appartient pas à votre compte.</td></tr>
        <tr><td><code>409</code></td><td>Ce domaine est déjà enregistré.</td></tr>
        <tr><td><code>500</code></td><td>Erreur côté serveur.</td></tr>
      </tbody>
    </table></div>
  </section>
</div>

{#snippet endpoint(e: Endpoint)}
  {@const cmd = curlExample(base, e)}
  <article class="card box ep">
    <h3><span class="m {e.method.toLowerCase()}">{e.method}</span><code class="p">{e.path}</code></h3>
    <p class="d"><b>{e.title}.</b> {e.desc}</p>
    <pre class="pre">{cmd}</pre>
    {#if e.response}<p class="rl muted">Réponse</p><pre class="pre resp">{e.response}</pre>{/if}
    <CopyButton text={cmd} label="Copier la commande" />
  </article>
{/snippet}

<style>
  .doc { display: grid; gap: 14px; min-width: 0; max-width: 860px; margin: 0 auto; padding: 24px 0 48px; }
  header { padding: 0 2px; }
  .back { font-size: 13.5px; }
  h1 { font-size: 28px; margin: 6px 0 4px; letter-spacing: -0.02em; }
  .lead { margin: 0; max-width: 60ch; }
  h2 { font-size: 17px; margin: 0 0 8px; }
  h3 { font-size: 14.5px; margin: 16px 0 4px; }
  .toc { display: flex; gap: 4px 6px; flex-wrap: wrap; padding: 8px; }
  .toc a { padding: 5px 10px; border-radius: var(--r-sm); font-size: 13.5px; color: var(--ink-2); font-weight: 500; }
  .toc a:hover { background: var(--wash); color: var(--ink); text-decoration: none; }
  .box { padding: 18px 20px; min-width: 0; scroll-margin-top: 70px; }
  .box p { margin: 0 0 10px; max-width: 72ch; line-height: 1.55; }
  .notes { margin: 12px 0 0; padding-left: 18px; display: grid; gap: 6px; max-width: 72ch; line-height: 1.5; }
  code { font-family: ui-monospace, 'SF Mono', Menlo, Consolas, monospace; font-size: 0.9em; background: var(--wash); padding: 1px 5px; border-radius: 5px; }
  .pre code { background: none; padding: 0; }
  .scroll { overflow-x: auto; margin: 4px 0 12px; }
  .table td:first-child, .table th:first-child { white-space: nowrap; }
  .group { display: grid; gap: 12px; scroll-margin-top: 70px; }
  .gt { margin: 10px 2px 0; }
  .gi { margin: -6px 2px 0; max-width: 72ch; line-height: 1.5; }
  .ep h3 { display: flex; align-items: center; gap: 10px; margin: 0 0 6px; flex-wrap: wrap; }
  .p { background: none; padding: 0; font-size: 14px; font-weight: 550; word-break: break-all; }
  .m { font-size: 11.5px; font-weight: 650; padding: 2px 8px; border-radius: 6px; letter-spacing: 0.02em; background: var(--wash); color: var(--ink-2); }
  .m.get { background: color-mix(in srgb, var(--up) 16%, transparent); color: var(--up); }
  .m.post { background: var(--accent-soft); color: var(--accent); }
  .m.patch { background: color-mix(in srgb, var(--series-2) 18%, transparent); color: var(--series-2); }
  .m.delete { background: color-mix(in srgb, var(--down) 15%, transparent); color: var(--down); }
  .d { margin-bottom: 12px; }
  .rl { font-size: 12.5px; margin: 0 0 4px; }
  .resp { margin-bottom: 12px; }
  :global(.doc .pre) { margin-bottom: 10px; }
</style>
