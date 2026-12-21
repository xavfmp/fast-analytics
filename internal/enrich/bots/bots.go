// Package bots decides whether a hit comes from an automated client and, when
// it can, which one.
package bots

import (
	"strings"

	"fastanalytics/internal/enrich/geo"
	"fastanalytics/internal/enrich/ua"
)

// Categories of automated clients.
const (
	Search     = "search"     // search engines
	AI         = "ai"         // AI assistants and AI training crawlers
	SEO        = "seo"        // SEO / marketing / data crawlers
	Social     = "social"     // link previews of social networks and messengers
	Scanner    = "scanner"    // internet-wide scanners and security tools
	Monitor    = "monitor"    // uptime and performance monitors
	Feed       = "feed"       // feed readers and fetchers
	Tool       = "tool"       // HTTP libraries, command-line tools, headless browsers
	Datacenter = "datacenter" // browser-like client coming from a hosting provider
	Other      = "other"      // known robot of another kind
	Unknown    = "unknown"    // automated but unidentified
)

// Match names the robot behind a hit.
type Match struct{ Name, Category string }

// datacenterASNs lists large hosting/cloud providers whose address space
// almost never carries real visitors.
var datacenterASNs = map[uint32]bool{
	16509: true, 14618: true, // Amazon
	15169: true, 396982: true, 19527: true, // Google
	8075:   true,              // Microsoft Azure
	14061:  true,              // DigitalOcean
	16276:  true,              // OVH
	24940:  true,              // Hetzner
	63949:  true,              // Akamai / Linode
	20473:  true,              // Vultr
	45102:  true,              // Alibaba Cloud
	132203: true,              // Tencent Cloud
	31898:  true,              // Oracle Cloud
	12876:  true,              // Scaleway
	51167:  true,              // Contabo
	60781:  true, 28753: true, // Leaseweb
}

type signature struct{ marker, name, category string }

// signatures are tried in order against the lower-cased User-Agent, most
// specific first. They complete the Matomo bot database, which predates the AI
// crawlers and knows few scanners.
var signatures = []signature{
	// AI assistants and AI crawlers
	{"gptbot", "GPTBot", AI}, {"chatgpt-user", "ChatGPT-User", AI}, {"chatgpt agent", "ChatGPT Agent", AI},
	{"oai-searchbot", "OAI-SearchBot", AI},
	{"claudebot", "ClaudeBot", AI}, {"claude-user", "Claude-User", AI}, {"claude-searchbot", "Claude-SearchBot", AI},
	{"claude-web", "Claude-Web", AI}, {"anthropic-ai", "Anthropic AI", AI},
	{"perplexitybot", "PerplexityBot", AI}, {"perplexity-user", "Perplexity-User", AI},
	{"meta-externalagent", "Meta AI", AI}, {"meta-externalfetcher", "Meta AI (fetch)", AI}, {"meta-webindexer", "Meta AI (index)", AI},
	{"google-extended", "Google-Extended", AI}, {"googleother", "GoogleOther", AI}, {"google-cloudvertexbot", "Google Vertex AI", AI},
	{"gemini-deep-research", "Gemini Deep Research", AI}, {"google-notebooklm", "NotebookLM", AI},
	{"bytespider", "Bytespider (ByteDance)", AI}, {"amazonbot", "Amazonbot", AI}, {"amazon-kendra", "Amazon Kendra", AI},
	{"applebot-extended", "Applebot-Extended", AI}, {"ccbot", "CCBot (Common Crawl)", AI},
	{"cohere-ai", "Cohere", AI}, {"cohere-training", "Cohere", AI}, {"mistralai-user", "MistralAI-User", AI},
	{"duckassistbot", "DuckAssistBot", AI}, {"youbot", "YouBot", AI}, {"diffbot", "Diffbot", AI},
	{"ai2bot", "AI2Bot", AI}, {"omgili", "Omgili", AI}, {"timpibot", "Timpibot", AI}, {"imagesiftbot", "ImagesiftBot", AI},
	{"petalbot", "PetalBot (Huawei)", AI}, {"friendlycrawler", "FriendlyCrawler", AI}, {"kangaroo bot", "Kangaroo Bot", AI},
	{"webzio", "Webz.io", AI}, {"scrapybot", "Scrapy", Tool}, {"firecrawl", "Firecrawl", AI}, {"crawl4ai", "Crawl4AI", AI},
	{"novaact", "Amazon Nova Act", AI}, {"phindbot", "PhindBot", AI}, {"andibot", "Andibot", AI},
	{"semanticscholarbot", "SemanticScholarBot", AI}, {"iaskspider", "iAskSpider", AI}, {"brightbot", "Brightbot", AI},

	// Search engines
	{"googlebot", "Googlebot", Search}, {"google-inspectiontool", "Googlebot", Search}, {"storebot-google", "Googlebot", Search},
	{"adsbot-google", "Googlebot", Search}, {"mediapartners-google", "Googlebot", Search}, {"apis-google", "Googlebot", Search},
	{"feedfetcher-google", "Googlebot", Search}, {"google-read-aloud", "Googlebot", Search}, {"google-site-verification", "Googlebot", Search},
	{"bingbot", "Bingbot", Search}, {"bingpreview", "Bingbot", Search}, {"msnbot", "Bingbot", Search}, {"adidxbot", "Bingbot", Search},
	{"duckduckbot", "DuckDuckBot", Search}, {"duckduckgo-favicons-bot", "DuckDuckBot", Search},
	{"baiduspider", "Baiduspider", Search}, {"yandexbot", "YandexBot", Search}, {"yandex.com/bots", "YandexBot", Search},
	{"yandeximages", "YandexBot", Search}, {"yandexmobile", "YandexBot", Search},
	{"applebot", "Applebot", Search}, {"yahoo! slurp", "Yahoo Slurp", Search}, {"slurp", "Yahoo Slurp", Search},
	{"qwantify", "Qwantbot", Search}, {"qwantbot", "Qwantbot", Search}, {"seznambot", "SeznamBot", Search},
	{"360spider", "360Spider", Search}, {"yisouspider", "YisouSpider", Search},
	{"naverbot", "NaverBot", Search}, {"yeti/", "NaverBot", Search}, {"sogou web spider", "Sogou", Search}, {"sogou news spider", "Sogou", Search}, {"daumoa", "Daum", Search}, {"coccocbot", "CocBot", Search}, {"mojeek", "MojeekBot", Search},
	{"exabot", "Exabot", Search}, {"bravebot", "Brave Search", Search},
	{"yacybot", "YaCy", Search}, {"gigabot", "Gigabot", Search}, {"ia_archiver", "Alexa / Internet Archive", Search},
	{"archive.org_bot", "Internet Archive", Search}, {"heritrix", "Internet Archive", Search}, {"wayback", "Internet Archive", Search},
	{"toutiaospider", "Toutiao Spider", Search}, {"sosospider", "Sosospider", Search},
	{"startpagebot", "Startpage", Search}, {"neevabot", "Neeva", Search}, {"pinterestbot", "Pinterest", Social},

	// SEO, marketing and data crawlers
	{"ahrefsbot", "AhrefsBot", SEO}, {"ahrefssiteaudit", "AhrefsBot", SEO}, {"semrushbot", "SemrushBot", SEO}, {"mj12bot", "MJ12bot (Majestic)", SEO},
	{"dotbot", "DotBot (Moz)", SEO}, {"rogerbot", "Rogerbot (Moz)", SEO}, {"blexbot", "BLEXBot", SEO}, {"dataforseobot", "DataForSeoBot", SEO},
	{"serpstatbot", "SerpstatBot", SEO}, {"seokicks", "SEOkicks", SEO}, {"screaming frog", "Screaming Frog", SEO},
	{"sistrix", "Sistrix", SEO}, {"seranking", "SE Ranking", SEO}, {"barkrowler", "Barkrowler", SEO}, {"megaindex", "MegaIndex", SEO},
	{"linkdexbot", "Linkdex", SEO}, {"lipperhey", "Lipperhey", SEO}, {"openlinkprofiler", "OpenLinkProfiler", SEO}, {"zoominfobot", "ZoomInfo", SEO},
	{"domainstatsbot", "DomainStatsBot", SEO}, {"mail.ru_bot", "Mail.ru Bot", SEO}, {"spbot", "SPbot", SEO}, {"contentkingapp", "ContentKing", SEO},
	{"siteimprove", "Siteimprove", SEO}, {"similarweb", "SimilarWeb", SEO}, {"buzzsumo", "BuzzSumo", SEO}, {"cognitiveseo", "cognitiveSEO", SEO},
	{"awariobot", "Awario", SEO}, {"mediatoolkitbot", "Mediatoolkit", SEO}, {"proximic", "Proximic", SEO}, {"grapeshot", "Grapeshot", SEO},
	{"integralads", "Integral Ad Science", SEO}, {"doubleverify", "DoubleVerify", SEO}, {"admantx", "Admantx", SEO}, {"datanyze", "Datanyze", SEO},
	{"builtwith", "BuiltWith", SEO}, {"wappalyzer", "Wappalyzer", SEO}, {"w3techs", "W3Techs", SEO}, {"cliqzbot", "Cliqz", SEO},

	// Social networks and messengers (link previews)
	{"facebookexternalhit", "Facebook", Social}, {"facebookbot", "Facebook", Social}, {"facebookcatalog", "Facebook", Social},
	{"twitterbot", "Twitterbot (X)", Social}, {"linkedinbot", "LinkedInBot", Social}, {"slackbot", "Slackbot", Social}, {"slack-imgproxy", "Slackbot", Social},
	{"discordbot", "Discordbot", Social}, {"telegrambot", "TelegramBot", Social}, {"whatsapp/", "WhatsApp", Social}, {"skypeuripreview", "Skype", Social},
	{"vkshare", "VK", Social}, {"redditbot", "Redditbot", Social},
	{"(mastodon/", "Mastodon", Social}, {"bluesky cardyb", "Bluesky", Social}, {"embedly", "Embedly", Social},
	{"iframely", "Iframely", Social}, {"signal-link-preview", "Signal", Social},
	{"google-pagerenderer", "Google PageRenderer", Social}, {"bitlybot", "Bitly", Social}, {"quora link preview", "Quora", Social},
	{"outbrain", "Outbrain", Social}, {"nuzzel", "Nuzzel", Social}, {"flipboard", "Flipboard", Social},

	// Internet-wide scanners and security tools
	{"censysinspect", "Censys", Scanner}, {"censys", "Censys", Scanner}, {"shodan", "Shodan", Scanner},
	{"expanse, a palo alto", "Palo Alto Expanse", Scanner}, {"palo alto networks", "Palo Alto Expanse", Scanner},
	{"zgrab", "ZGrab", Scanner}, {"masscan", "Masscan", Scanner}, {"nmap", "Nmap", Scanner}, {"nuclei", "Nuclei", Scanner},
	{"nikto", "Nikto", Scanner}, {"sqlmap", "sqlmap", Scanner}, {"wpscan", "WPScan", Scanner}, {"acunetix", "Acunetix", Scanner},
	{"nessus", "Nessus", Scanner}, {"openvas", "OpenVAS", Scanner}, {"qualys", "Qualys", Scanner}, {"netsparker", "Netsparker", Scanner},
	{"zaproxy", "OWASP ZAP", Scanner}, {"dirbuster", "DirBuster", Scanner}, {"gobuster", "Gobuster", Scanner},
	{"ffuf", "ffuf", Scanner}, {"feroxbuster", "Feroxbuster", Scanner}, {"httpx", "httpx (ProjectDiscovery)", Scanner},
	{"projectdiscovery", "ProjectDiscovery", Scanner}, {"binaryedge", "BinaryEdge", Scanner}, {"leakix", "LeakIX", Scanner},
	{"l9explore", "LeakIX", Scanner}, {"l9tcpid", "LeakIX", Scanner}, {"netcraft", "Netcraft", Scanner}, {"internet-measurement", "Internet Measurement", Scanner},
	{"internetmeasurement", "Internet Measurement", Scanner}, {"researchscan", "ResearchScan", Scanner}, {"stretchoid", "Stretchoid", Scanner},
	{"cypex", "Cypex", Scanner}, {"onyphe", "ONYPHE", Scanner}, {"fofa", "FOFA", Scanner}, {"zoomeye", "ZoomEye", Scanner},
	{"netlas", "Netlas", Scanner}, {"criminalip", "Criminal IP", Scanner}, {"securitytrails", "SecurityTrails", Scanner},
	{"greynoise", "GreyNoise", Scanner}, {"modatscanner", "Modat", Scanner}, {"hakrawler", "Hakrawler", Scanner}, {"arachni", "Arachni", Scanner},
	{"visionheight", "VisionHeight", Scanner}, {"alphastrike", "AlphaStrike", Scanner}, {"cortex xpanse", "Palo Alto Expanse", Scanner},
	{"security.ipip.net", "IPIP Security", Scanner}, {"abuse.ch", "abuse.ch", Scanner}, {"urlscan", "urlscan.io", Scanner},
	{"virustotal", "VirusTotal", Scanner}, {"phishtank", "PhishTank", Scanner}, {"sucuri", "Sucuri", Scanner}, {"detectify", "Detectify", Scanner},
	{"intruder.io", "Intruder", Scanner}, {"rapid7", "Rapid7", Scanner}, {"tenable", "Tenable", Scanner}, {"project sonar", "Rapid7 Sonar", Scanner},
	{"zmap", "ZMap", Scanner}, {"headlesschrome", "Headless Chrome", Tool},

	// Uptime and performance monitors
	{"uptimerobot", "UptimeRobot", Monitor}, {"pingdom", "Pingdom", Monitor}, {"statuscake", "StatusCake", Monitor},
	{"site24x7", "Site24x7", Monitor}, {"betteruptime", "Better Stack", Monitor}, {"betterstack", "Better Stack", Monitor},
	{"zabbix", "Zabbix", Monitor}, {"nagios", "Nagios", Monitor},
	{"gtmetrix", "GTmetrix", Monitor}, {"pagespeed", "PageSpeed", Monitor}, {"chrome-lighthouse", "Lighthouse", Monitor}, {"lighthouse", "Lighthouse", Monitor},
	{"webpagetest", "WebPageTest", Monitor}, {"checkly", "Checkly", Monitor}, {"hetrixtools", "HetrixTools", Monitor}, {"freshping", "Freshping", Monitor},
	{"uptime-kuma", "Uptime Kuma", Monitor}, {"updown.io", "updown.io", Monitor}, {"montastic", "Montastic", Monitor}, {"alertra", "Alertra", Monitor},
	{"dareboost", "Dareboost", Monitor}, {"catchpoint", "Catchpoint", Monitor}, {"thousandeyes", "ThousandEyes", Monitor},
	{"blackbox exporter", "Prometheus Blackbox", Monitor}, {"monitis", "Monitis", Monitor}, {"host-tracker", "Host-Tracker", Monitor},
	{"w3c_validator", "W3C Validator", Monitor}, {"w3c-checklink", "W3C Validator", Monitor}, {"validator.nu", "W3C Validator", Monitor},

	// Feed readers and fetchers
	{"feedly", "Feedly", Feed}, {"feedburner", "FeedBurner", Feed}, {"inoreader", "Inoreader", Feed}, {"newsblur", "NewsBlur", Feed},
	{"feedbin", "Feedbin", Feed}, {"theoldreader", "The Old Reader", Feed}, {"miniflux", "Miniflux", Feed}, {"tt-rss", "Tiny Tiny RSS", Feed},
	{"freshrss", "FreshRSS", Feed}, {"netnewswire", "NetNewsWire", Feed}, {"flipboardproxy", "Flipboard", Feed}, {"feedparser", "Feedparser", Feed},
	{"rssbot", "RSS bot", Feed},

	// HTTP libraries, command-line tools, headless browsers
	{"python-requests", "python-requests", Tool}, {"python-urllib", "python-urllib", Tool}, {"python-httpx", "python-httpx", Tool},
	{"aiohttp", "aiohttp", Tool}, {"curl/", "curl", Tool}, {"wget/", "Wget", Tool}, {"go-http-client", "Go HTTP client", Tool},
	{"java/", "Java", Tool}, {"libwww-perl", "libwww-perl", Tool}, {"scrapy", "Scrapy", Tool}, {"httpclient", "HTTP client", Tool},
	{"okhttp", "OkHttp", Tool}, {"node-fetch", "node-fetch", Tool}, {"axios", "axios", Tool}, {"undici", "undici", Tool},
	{"phantomjs", "PhantomJS", Tool}, {"puppeteer", "Puppeteer", Tool}, {"playwright", "Playwright", Tool},
	{"selenium", "Selenium", Tool}, {"apache-httpclient", "Apache HttpClient", Tool}, {"jersey/", "Jersey", Tool}, {"guzzlehttp", "Guzzle", Tool},
	{"postmanruntime", "Postman", Tool}, {"restsharp", "RestSharp", Tool},
	{"mechanize", "Mechanize", Tool}, {"colly", "Colly", Tool}, {"httrack", "HTTrack", Tool},
}

// genericMarkers flag robots whose name we do not know.
var genericMarkers = []string{"bot/", "bot;", "bot)", "bot+", "crawl", "spider"}

// categories maps the Matomo database categories onto ours.
var categories = map[string]string{
	"search bot": Search, "security search bot": Scanner, "security checker": Scanner, "social media agent": Social,
	"site monitor": Monitor, "validator": Monitor, "benchmark": Monitor, "feed fetcher": Feed, "feed parser": Feed,
	"feed reader": Feed, "read-it-later service": Feed, "crawler": Other, "search tools": Search, "service agent": Other,
}

func IsDatacenterASN(asn uint32) bool { return datacenterASNs[asn] }

// Identify reports whether the hit comes from an automated client, and names
// it as precisely as it can.
func Identify(r ua.Result, g geo.Geo, rawUA string) (Match, bool) {
	if strings.TrimSpace(rawUA) == "" {
		return Match{"User-Agent vide", Unknown}, true
	}
	l := strings.ToLower(rawUA)
	for _, s := range signatures {
		if strings.Contains(l, s.marker) {
			return Match{s.name, s.category}, true
		}
	}
	if r.IsBot {
		if r.BotName != "" {
			c, ok := categories[strings.ToLower(r.BotCategory)]
			if !ok {
				c = Other
			}
			return Match{r.BotName, c}, true
		}
		return Match{"Robot non identifié", Unknown}, true
	}
	for _, m := range genericMarkers {
		if strings.Contains(l, m) {
			return Match{"Robot non identifié", Unknown}, true
		}
	}
	if IsDatacenterASN(g.ASN) {
		name := "Datacenter"
		if g.ASOrg != "" {
			name += " · " + g.ASOrg
		}
		return Match{name, Datacenter}, true
	}
	return Match{}, false
}

// Reject reports whether the hit must be kept out of the visitor statistics.
func Reject(r ua.Result, g geo.Geo, rawUA string) bool {
	_, ok := Identify(r, g, rawUA)
	return ok
}
