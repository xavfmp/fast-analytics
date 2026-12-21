import { get } from 'svelte/store';
import { locale, tk, tr } from './i18n';
import type { Row } from './types';

const DEVICES: Record<string, string> = { desktop: tk('Ordinateur'), mobile: tk('Mobile'), tablet: tk('Tablette'), tv: tk('Télévision'), other: tk('Autre') };

// DB-IP only ships English names; these are the ones whose French form differs.
const REGIONS_FR: Record<string, string> = {
  // France
  'Brittany': 'Bretagne', 'Normandy': 'Normandie', 'New Aquitaine': 'Nouvelle-Aquitaine', 'Nouvelle-Aquitaine': 'Nouvelle-Aquitaine',
  'Corsica': 'Corse', 'Overseas France': 'Outre-mer', 'French Guiana': 'Guyane',
  'Reunion': 'La Réunion', 'Guadeloupe': 'Guadeloupe', 'Martinique': 'Martinique', 'Mayotte': 'Mayotte',
  // Belgique, Suisse, Luxembourg
  'Wallonia': 'Wallonie', 'Flanders': 'Flandre', 'Brussels Capital': 'Bruxelles-Capitale', 'Brussels': 'Bruxelles',
  'Flemish Brabant': 'Brabant flamand', 'Walloon Brabant': 'Brabant wallon', 'West Flanders': 'Flandre-Occidentale', 'East Flanders': 'Flandre-Orientale',
  'Antwerp': 'Anvers', 'Liège': 'Liège', 'Hainaut': 'Hainaut', 'Namur': 'Namur', 'Luxembourg': 'Luxembourg',
  'Geneva': 'Genève', 'Zurich': 'Zurich', 'Bern': 'Berne', 'Basel-Stadt': 'Bâle-Ville', 'Basel-Landschaft': 'Bâle-Campagne', 'Lucerne': 'Lucerne', 'Fribourg': 'Fribourg', 'Valais': 'Valais', 'Vaud': 'Vaud', 'Ticino': 'Tessin', 'Grisons': 'Grisons',
  // Allemagne
  'Bavaria': 'Bavière', 'North Rhine-Westphalia': 'Rhénanie-du-Nord-Westphalie', 'Lower Saxony': 'Basse-Saxe', 'Saxony': 'Saxe',
  'Saxony-Anhalt': 'Saxe-Anhalt', 'Hesse': 'Hesse', 'Rhineland-Palatinate': 'Rhénanie-Palatinat', 'Thuringia': 'Thuringe',
  'Mecklenburg-Vorpommern': 'Mecklembourg-Poméranie-Occidentale', 'Baden-Württemberg': 'Bade-Wurtemberg', 'Saarland': 'Sarre',
  'Berlin': 'Berlin', 'Hamburg': 'Hambourg', 'Bremen': 'Brême', 'Brandenburg': 'Brandebourg', 'Schleswig-Holstein': 'Schleswig-Holstein',
  // Royaume-Uni, Irlande
  'England': 'Angleterre', 'Scotland': 'Écosse', 'Wales': 'Pays de Galles', 'Northern Ireland': 'Irlande du Nord',
  // Pays-Bas
  'South Holland': 'Hollande-Méridionale', 'North Holland': 'Hollande-Septentrionale', 'North Brabant': 'Brabant-Septentrional',
  'Zeeland': 'Zélande', 'Friesland': 'Frise', 'Gelderland': 'Gueldre', 'Limburg': 'Limbourg', 'Overijssel': 'Overijssel', 'Utrecht': 'Utrecht', 'Drenthe': 'Drenthe', 'Groningen': 'Groningue', 'Flevoland': 'Flevoland',
  // Italie
  'Lombardy': 'Lombardie', 'Tuscany': 'Toscane', 'Sicily': 'Sicile', 'Sardinia': 'Sardaigne', 'Piedmont': 'Piémont', 'Apulia': 'Pouilles',
  'Lazio': 'Latium', 'Campania': 'Campanie', 'Calabria': 'Calabre', 'Liguria': 'Ligurie', 'Veneto': 'Vénétie', 'Emilia-Romagna': 'Émilie-Romagne',
  "Aosta Valley": "Vallée d'Aoste", 'Umbria': 'Ombrie', 'Marche': 'Marches', 'Abruzzo': 'Abruzzes', 'Basilicata': 'Basilicate', 'Molise': 'Molise',
  'Trentino-South Tyrol': 'Trentin-Haut-Adige', 'Friuli-Venezia Giulia': 'Frioul-Vénétie julienne',
  // Espagne, Portugal
  'Andalusia': 'Andalousie', 'Catalonia': 'Catalogne', 'Basque Country': 'Pays basque', 'Valencian Community': 'Communauté valencienne',
  'Galicia': 'Galice', 'Castile and León': 'Castille-et-León', 'Castilla-La Mancha': 'Castille-La Manche', 'Balearic Islands': 'Îles Baléares',
  'Canary Islands': 'Îles Canaries', 'Community of Madrid': 'Communauté de Madrid', 'Aragon': 'Aragon', 'Asturias': 'Asturies', 'Navarre': 'Navarre',
  'Murcia': 'Murcie', 'Extremadura': 'Estrémadure', 'Cantabria': 'Cantabrie', 'La Rioja': 'La Rioja',
  'Lisbon': 'Lisbonne', 'Porto': 'Porto', 'Santarém': 'Santarém', 'Azores': 'Açores', 'Madeira': 'Madère',
  // Autres
  'Istanbul': 'Istanbul', 'Quebec': 'Québec', 'Ontario': 'Ontario', 'New York': 'New York', 'California': 'Californie', 'Texas': 'Texas', 'Florida': 'Floride',
  'Louisiana': 'Louisiane', 'Pennsylvania': 'Pennsylvanie', 'Virginia': 'Virginie', 'West Virginia': 'Virginie-Occidentale', 'Carolina': 'Caroline',
  'North Carolina': 'Caroline du Nord', 'South Carolina': 'Caroline du Sud', 'New Jersey': 'New Jersey',
};

const regionNames: Partial<Record<string, Intl.DisplayNames>> = {};
function countryName(code: string): string {
  try {
    const l = get(locale);
    regionNames[l] ??= new Intl.DisplayNames([l], { type: 'region' });
    return regionNames[l]!.of(code) ?? code;
  } catch {
    return code;
  }
}

/** True when the row's value can be used as a filter (the API rejects empty values). */
export function isFilterable(row: Row): boolean {
  return row.value !== '' && row.value !== '0';
}

/** Human label of a breakdown value. */
export function valueLabel(dim: string, value: string, label?: string): string {
  if (value === '' || (dim === 'asn' && value === '0')) return dim === 'referrer' ? tr('Direct / inconnu') : tr('Inconnu');
  switch (dim) {
    case 'country': return countryName(value);
    case 'region': return get(locale) === 'fr' ? (REGIONS_FR[value] ?? value) : value;
    case 'asn': return label ? `${label} (AS${value})` : `AS${value}`;
    case 'device_type': return DEVICES[value] ? tr(DEVICES[value]) : value;
    default: return value;
  }
}
