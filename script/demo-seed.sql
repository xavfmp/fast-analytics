-- Données de démonstration : ~60 jours de visites fictives pour UN site.
-- Idempotent : efface d'abord toutes les données du site, puis les régénère
-- à partir de l'heure courante. Lancé par script/demo-seed.sh.
ALTER TABLE hits DELETE WHERE site_id = {site:UInt32} SETTINGS mutations_sync = 2;
ALTER TABLE rollup_hour DELETE WHERE site_id = {site:UInt32} SETTINGS mutations_sync = 2;

INSERT INTO hits (site_id, ts, visitor, kind, path, referrer_host, referrer_path, utm_source, utm_medium, utm_campaign, country, region, city, asn, as_org, browser, browser_ver, os, os_ver, device_type, screen_class, lat, lon)
WITH
  [('FR','Île-de-France','Paris',48.86,2.35),('FR','Île-de-France','Paris',48.86,2.35),('FR','Île-de-France','Paris',48.86,2.35),('FR','Auvergne-Rhône-Alpes','Lyon',45.76,4.84),('FR','Auvergne-Rhône-Alpes','Lyon',45.76,4.84),('FR','Provence-Alpes-Côte d''Azur','Marseille',43.30,5.37),('FR','Nouvelle-Aquitaine','Bordeaux',44.84,-0.58),('FR','Occitanie','Toulouse',43.60,1.44),('FR','Pays de la Loire','Nantes',47.22,-1.55),('FR','Hauts-de-France','Lille',50.63,3.06),('FR','Grand Est','Strasbourg',48.58,7.75),('FR','Brittany','Rennes',48.11,-1.68),('FR','Normandy','Rouen',49.44,1.10),('DE','Berlin','Berlin',52.52,13.40),('DE','Bavaria','Munich',48.14,11.58),('GB','England','London',51.51,-0.13),('GB','England','London',51.51,-0.13),('GB','Scotland','Edinburgh',55.95,-3.19),('US','New York','New York',40.71,-74.01),('US','California','San Francisco',37.77,-122.42),('US','Texas','Austin',30.27,-97.74),('US','Washington','Seattle',47.61,-122.33),('BE','Brussels','Brussels',50.85,4.35),('BE','Brussels','Brussels',50.85,4.35),('CH','Zurich','Zurich',47.38,8.54),('CA','Quebec','Montréal',45.50,-73.57),('ES','Madrid','Madrid',40.42,-3.70),('IT','Lombardy','Milan',45.46,9.19),('NL','North Holland','Amsterdam',52.37,4.90),('JP','Tokyo','Tokyo',35.68,139.69),('BR','São Paulo','São Paulo',-23.55,-46.63),('IN','Karnataka','Bengaluru',12.97,77.59),('SE','Stockholm','Stockholm',59.33,18.07),('PT','Lisbon','Lisbon',38.72,-9.14)] AS geo,
  [(3215,'Orange'),(12322,'Free'),(15557,'SFR'),(5410,'Bouygues Telecom'),(3320,'Deutsche Telekom'),(2856,'BT'),(7922,'Comcast'),(16509,'Amazon'),(15169,'Google')] AS isp,
  [('Chrome','126'),('Chrome','126'),('Chrome','125'),('Safari','17'),('Safari','17'),('Firefox','127'),('Edge','126'),('Brave','1')] AS br,
  [('Windows','11'),('macOS','14'),('macOS','14'),('Linux',''),('Android','14'),('iOS','17'),('Android','13'),('Windows','10')] AS osl,
  [('',''),('',''),('',''),('',''),('google.com',''),('google.com',''),('google.com',''),('duckduckgo.com',''),('news.ycombinator.com','/item'),('github.com','/xavfmp/fast-analytics'),('reddit.com','/r/selfhosted'),('linkedin.com',''),('bing.com',''),('twitter.com',''),('lemonde.fr','/pixels')] AS refs,
  [('','',''),('','',''),('','',''),('','',''),('','',''),('','',''),('newsletter','email','lancement'),('twitter','social','lancement'),('google','cpc','brand')] AS utms,
  [8,9,9,10,10,10,11,11,11,12,13,14,14,15,15,16,16,17,18,20,21,22,9,10,11,14,15,16,10,13,14,15,11,10,19,12,13] AS hrs
SELECT {site:UInt32}, ts, v, 'pageview',
  arrayElement(['/','/','/','/pricing','/pricing','/docs/installation','/docs/installation','/docs/api/stats','/blog/cookieless','/blog/lancer-son-analytics','/blog/rgpd-sans-bandeau','/changelog','/a-propos','/contact','/docs/configuration'], 1 + toUInt32(pow(rr, 1.6) * 15) % 15),
  refs[1 + r1 % length(refs)].1, refs[1 + r1 % length(refs)].2,
  utms[1 + r2 % length(utms)].1, utms[1 + r2 % length(utms)].2, utms[1 + r2 % length(utms)].3,
  geo[1 + v % length(geo)].1, geo[1 + v % length(geo)].2, geo[1 + v % length(geo)].3,
  isp[1 + v % length(isp)].1, isp[1 + v % length(isp)].2,
  br[1 + (v DIV 3) % length(br)].1, br[1 + (v DIV 3) % length(br)].2,
  osl[1 + (v DIV 5) % length(osl)].1, osl[1 + (v DIV 5) % length(osl)].2,
  arrayElement(['desktop','desktop','desktop','mobile','mobile','tablet'], 1 + v % 6),
  arrayElement(['lg','lg','md','sm','sm','xl'], 1 + v % 6),
  geo[1 + v % length(geo)].4, geo[1 + v % length(geo)].5
FROM (
  SELECT
    toStartOfDay(now()) - toIntervalDay(toUInt32(60 * pow(rand(1)/4294967295, 1.12))) + toIntervalHour(arrayElement(hrs, 1 + rand(2) % length(hrs))) + toIntervalSecond(rand(3) % 3600) AS ts,
    toUInt64(1000 + (rand(4) % 2600)) AS v,
    rand(5)/4294967295 AS rr,
    rand(6) AS r1,
    rand(7) AS r2
  FROM numbers(78000)
)
WHERE ts <= now() - toIntervalMinute(2) AND NOT (toDayOfWeek(ts) >= 6 AND rand(9) % 10 < 4);

INSERT INTO hits (site_id, ts, visitor, kind, path, referrer_host, country, region, city, browser, os, device_type, screen_class, lat, lon)
SELECT {site:UInt32}, now() - toIntervalSecond(rand(1) % 1500), 5000 + rand(2) % 40, 'pageview',
  arrayElement(['/','/pricing','/docs/installation','/blog/cookieless'], 1 + rand(3) % 4),
  arrayElement(['','google.com','github.com'], 1 + rand(4) % 3),
  c.1, c.2, c.3, 'Chrome', 'macOS', 'desktop', 'lg', c.4, c.5
FROM (SELECT arrayElement([('FR','Île-de-France','Paris',48.86,2.35),('FR','Auvergne-Rhône-Alpes','Lyon',45.76,4.84),('DE','Berlin','Berlin',52.52,13.40),('GB','England','London',51.51,-0.13),('US','New York','New York',40.71,-74.01),('JP','Tokyo','Tokyo',35.68,139.69)], 1 + rand(5) % 6) AS c FROM numbers(60));

INSERT INTO hits (site_id, ts, visitor, kind, path, country, event_name, props)
SELECT {site:UInt32}, now() - toIntervalSecond(rand(1) % (14*86400)), 1000 + rand(2) % 2600, 'event', '/pricing', 'FR',
  arrayElement(['inscription','telechargement','contact'], 1 + rand(3) % 3), '{}'
FROM numbers(400);
