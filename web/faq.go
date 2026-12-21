package web

import (
	"encoding/json"
	"html/template"
)

// faqItem is one question of the landing page's FAQ, in French (the source language).
type faqItem struct{ Q, A string }

// landingFAQ is shown on the landing page and repeated as FAQPage structured data.
var landingFAQ = []faqItem{
	{"Faut-il afficher un bandeau de cookies ?",
		"fastanalytics ne dépose aucun cookie et n'écrit rien dans le navigateur de vos visiteurs : il n'y a donc pas de bandeau de consentement à afficher pour lui. Les autorités de protection des données, comme la CNIL, publient les conditions dans lesquelles une mesure d'audience est exemptée de consentement : vérifiez celles qui s'appliquent à votre situation."},
	{"Comment compte-t-il les visiteurs sans cookie ni adresse IP stockée ?",
		"Un condensé (SHA-256) est calculé à partir du site, de l'adresse IP, du navigateur et d'un sel secret renouvelé chaque jour. L'adresse IP n'est jamais écrite sur disque : elle sert un instant à calculer ce condensé et à reconnaître le pays et la ville. Comme le sel change tous les jours, un visiteur ne peut pas être suivi d'un jour à l'autre : on compte des visites, pas des personnes."},
	{"Quelle différence avec Matomo ?",
		"fastanalytics est plus léger : un seul binaire Go avec l'interface embarquée, ClickHouse pour les visites et SQLite pour les comptes, sans PHP ni MySQL. Il est sans cookie par construction, sans réglage de confidentialité à faire. En contrepartie, il a moins de fonctions : pas d'objectifs, d'e-commerce ni de cartes de clics."},
	{"Peut-il remplacer Google Analytics ?",
		"Pour mesurer l'audience, oui : visiteurs, pages vues, sources et campagnes UTM, pays, régions et villes, navigateurs, appareils et temps réel. Il ne gère pas les événements personnalisés ni les entonnoirs de conversion. Si vous en avez besoin, il ne convient pas."},
	{"Ralentit-il mon site ?",
		"Non : le script fait moins de 1 Ko, se charge avec defer et ne bloque pas l'affichage de la page."},
	{"Où sont stockées les données ?",
		"Si vous l'hébergez vous-même, chez vous : ClickHouse pour les visites, SQLite pour les comptes. La géolocalisation utilise une base locale (DB-IP), sans service tiers, et rien n'est envoyé ailleurs."},
	{"Tous les visiteurs sont-ils comptés ?",
		"Non. Le script respecte Do Not Track et Global Privacy Control : ces visiteurs ne sont pas comptés. Les visiteurs sans JavaScript ne le sont pas non plus, et certains bloqueurs de publicité peuvent bloquer les scripts de mesure d'audience."},
	{"Et les robots (Google, ChatGPT, Shodan…) ?",
		"Ils sont écartés des statistiques de visiteurs. Un onglet Robots les liste à part, par nom et catégorie, sans aucune adresse IP. Seuls ceux qui exécutent le script ou chargent l'image de suivi sont visibles."},
	{"Est-ce gratuit ?",
		"Oui. Le code est libre (licence AGPL-3.0) et l'auto-hébergement n'impose aucune limite de sites ni de visites."},
	{"Comment l'installer ?",
		"Avec Docker Compose : une commande lance l'application et ClickHouse. Vous créez ensuite un compte, ajoutez un site et collez une ligne dans le <head> de vos pages. Le guide est dans le dépôt GitHub."},
}

// faqFor returns the FAQ in lang and its FAQPage structured data.
func faqFor(lang string) ([]faqItem, template.JS) {
	items := make([]faqItem, len(landingFAQ))
	type answer struct {
		Type string `json:"@type"`
		Text string `json:"text"`
	}
	type question struct {
		Type   string `json:"@type"`
		Name   string `json:"name"`
		Answer answer `json:"acceptedAnswer"`
	}
	qs := make([]question, len(landingFAQ))
	for i, f := range landingFAQ {
		items[i] = faqItem{translate(lang, f.Q), translate(lang, f.A)}
		qs[i] = question{"Question", items[i].Q, answer{"Answer", items[i].A}}
	}
	b, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@type": "FAQPage", "inLanguage": lang, "mainEntity": qs})
	return items, template.JS(b) // our own text, marshalled: never user input
}
