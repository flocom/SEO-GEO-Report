package i18n

// Google Ads texts. They live in their own file and are merged into the
// catalog (messages) and the glossary at init.

var gadsMessages = map[string][2]string{
	"src.gads": {"Google Ads", "Google Ads"},
	"cat.ads":  {"Publicité", "Advertising"},

	"sec.google_ads.title": {"Google Ads (publicité)", "Google Ads (advertising)"},
	"sec.google_ads.intro": {
		"Google Ads, ce sont les annonces payantes qui s’affichent dans Google, sur YouTube et sur des sites partenaires. Vous payez en général quand quelqu’un clique. Ces visites s’ajoutent aux visites gratuites présentées plus haut et s’arrêtent avec le budget. Cette partie montre ce que vous avez dépensé, ce que les annonces ont rapporté et où le budget est le mieux employé.",
		"Google Ads are the paid ads shown in Google, on YouTube and on partner websites. You usually pay when someone clicks. These visits come on top of the free visits shown above and stop with the budget. This part shows what you spent, what the ads brought in and where the budget works best.",
	},

	// KPI cards.
	"kpi.gads_cost.label":                  {"Budget dépensé", "Amount spent"},
	"kpi.gads_cost.explain":                {"Ce que vos annonces ont coûté sur la période.", "What your ads cost over the period."},
	"kpi.gads_cost.plain":                  {"Budget publicitaire dépensé", "Ad budget spent"},
	"kpi.gads_cost.term":                   {"Coût (Google Ads)", "Cost (Google Ads)"},
	"kpi.gads_clicks.label":                {"Clics sur les annonces", "Ad clicks"},
	"kpi.gads_clicks.explain":              {"Visites payantes arrivées par vos annonces Google.", "Paid visits brought by your Google ads."},
	"kpi.gads_clicks.plain":                {"Visites via la publicité", "Visits from ads"},
	"kpi.gads_clicks.term":                 {"Clics (Google Ads)", "Clicks (Google Ads)"},
	"kpi.gads_impressions.label":           {"Affichages des annonces", "Ad impressions"},
	"kpi.gads_impressions.explain":         {"Nombre de fois où vos annonces ont été vues.", "Number of times your ads were shown."},
	"kpi.gads_ctr.label":                   {"Taux de clic des annonces", "Ad click rate"},
	"kpi.gads_ctr.explain":                 {"Part des affichages d’annonces qui donnent un clic.", "Share of ad impressions that turn into a click."},
	"kpi.gads_avg_cpc.label":               {"Coût par clic", "Cost per click"},
	"kpi.gads_avg_cpc.explain":             {"Prix moyen payé pour une visite.", "Average price paid for one visit."},
	"kpi.gads_conversions.label":           {"Conversions publicitaires", "Ad conversions"},
	"kpi.gads_conversions.explain":         {"Achats, demandes ou appels obtenus grâce à vos annonces.", "Purchases, requests or calls obtained through your ads."},
	"kpi.gads_conversions.plain":           {"Résultats de la publicité", "Results from ads"},
	"kpi.gads_conversions.term":            {"Conversions (Google Ads)", "Conversions (Google Ads)"},
	"kpi.gads_conversion_rate.label":       {"Taux de conversion", "Conversion rate"},
	"kpi.gads_conversion_rate.explain":     {"Part des clics qui aboutissent à une conversion.", "Share of clicks that end in a conversion."},
	"kpi.gads_cost_per_conversion.label":   {"Coût par conversion", "Cost per conversion"},
	"kpi.gads_cost_per_conversion.explain": {"Budget nécessaire pour obtenir un achat ou un contact.", "Budget needed to get one purchase or lead."},
	"kpi.gads_cost_per_conversion.plain":   {"Prix d’un résultat", "Price of one result"},
	"kpi.gads_cost_per_conversion.term":    {"Coût par conversion (Google Ads)", "Cost per conversion (Google Ads)"},
	"kpi.gads_conversion_value.label":      {"Valeur des conversions", "Conversion value"},
	"kpi.gads_conversion_value.explain":    {"Ventes attribuées à vos annonces.", "Sales attributed to your ads."},
	"kpi.gads_roas.label":                  {"Retour sur dépense (ROAS)", "Return on ad spend (ROAS)"},
	"kpi.gads_roas.explain":                {"Ventes attribuées aux annonces, divisées par leur coût.", "Sales attributed to the ads, divided by their cost."},

	// Scorecard.
	"score.gads.name":          {"Publicité Google", "Google advertising"},
	"score.gads.up":            {"Vos annonces amènent plus de visites", "Your ads bring more visits"},
	"score.gads.down":          {"Vos annonces amènent moins de visites", "Your ads bring fewer visits"},
	"score.gads.stable":        {"Visites payantes stables", "Paid visits are stable"},
	"score.gads.none":          {"Visites payées via Google Ads", "Visits paid through Google Ads"},
	"score.gads.new":           {"Premières visites via vos annonces", "First visits from your ads"},
	"score.gads_conv.name":     {"Publicité Google", "Google advertising"},
	"score.gads_conv.up":       {"Vos annonces donnent plus de résultats", "Your ads bring more results"},
	"score.gads_conv.down":     {"Vos annonces donnent moins de résultats", "Your ads bring fewer results"},
	"score.gads_conv.stable":   {"Résultats des annonces stables", "Ad results are stable"},
	"score.gads_conv.none":     {"Achats ou contacts obtenus par vos annonces", "Purchases or leads from your ads"},
	"score.gads_conv.new":      {"Premiers résultats de vos annonces", "First results from your ads"},
	"unit.gads_results.one":    {"%s résultat", "%s result"},
	"unit.gads_results.other":  {"%s résultats", "%s results"},
	"chart.gads_clicks_daily":  {"Clics sur les annonces par jour", "Daily ad clicks"},
	"chart.gads_clicks_weekly": {"Clics sur les annonces par semaine", "Weekly ad clicks"},
	"chart.gads_cost_daily":    {"Budget dépensé par jour", "Daily spend"},
	"chart.gads_cost_weekly":   {"Budget dépensé par semaine", "Weekly spend"},
	"chart.gads_spend_type":    {"Dépense par type de campagne", "Spend by campaign type"},
	"chart.gads_spend_camp":    {"Dépense par campagne", "Spend by campaign"},
	"chart.gads_spend.center":  {"dépensés", "spent"},
	"chart.gads_conv":          {"Conversions par campagne", "Conversions by campaign"},
	"chart.gads_clicks_camp":   {"Clics par campagne", "Clicks by campaign"},
	"chart.gads_share":         {"Présence face aux concurrents", "Presence against competitors"},
	"chart.gads_share.sub":     {"Vos annonces ont obtenu %s des affichages possibles", "Your ads received %s of the possible impressions"},
	"chart.gads_devices":       {"Clics par appareil", "Clicks by device"},

	"lbl.gads_share_won":    {"Affichages obtenus", "Impressions received"},
	"lbl.gads_share_budget": {"Perdus faute de budget", "Lost to budget"},
	"lbl.gads_share_rank":   {"Perdus à cause du classement", "Lost to ad rank"},
	"lbl.gads_share_other":  {"Autres affichages perdus", "Other lost impressions"},
	"lbl.gads_tv":           {"Téléviseur", "TV screen"},

	"table.gads_campaigns":        {"Détail des campagnes", "Campaign details"},
	"table.gads_ad_groups":        {"Détail des groupes d’annonces", "Ad group details"},
	"table.gads_keywords":         {"Mots-clés achetés", "Keywords bought"},
	"table.gads_search_terms":     {"Recherches qui ont déclenché vos annonces", "Searches that triggered your ads"},
	"table.gads_search_terms.sub": {"Ce que les internautes ont vraiment tapé dans Google", "What people really typed in Google"},

	"col.gads_campaign":    {"Campagne", "Campaign"},
	"col.gads_ad_group":    {"Groupe d’annonces", "Ad group"},
	"col.gads_keyword":     {"Mot-clé", "Keyword"},
	"col.gads_search_term": {"Recherche", "Search term"},
	"col.gads_cost":        {"Dépense", "Spend"},
	"col.gads_cpc":         {"Coût / clic", "Cost / click"},
	"col.gads_conv":        {"Résultats", "Conv."},
	"col.gads_cpa":         {"Coût / résultat", "Cost / conv."},
	"col.gads_quality":     {"Qualité", "Quality"},

	"hint.gads_clicks": {
		"Le nombre de visites payantes dans le temps. La ligne pleine est la période analysée, la ligne en pointillés la période de comparaison. Un arrêt brutal correspond souvent à un budget épuisé ou à une campagne mise en pause.",
		"The number of paid visits over time. The solid line is the analysed period, the dashed line the comparison period. A sudden stop often means an exhausted budget or a paused campaign.",
	},
	"hint.gads_cost": {
		"Ce que vous avez payé dans le temps. Comparez cette courbe à celle des clics : si la dépense monte plus vite que les clics, chaque visite coûte plus cher.",
		"What you paid over time. Compare this curve with the clicks: when spend grows faster than clicks, each visit costs more.",
	},
	"hint.gads_spend": {
		"La répartition de votre budget. Vérifiez que l’essentiel va aux campagnes qui apportent des résultats.",
		"How your budget is split. Check that most of it goes to the campaigns that bring results.",
	},
	"hint.gads_conv": {
		"Les campagnes qui apportent le plus. À rapprocher de leur dépense, dans le tableau plus bas.",
		"The campaigns that bring the most. Compare with what they spend, in the table below.",
	},
	"hint.gads_share": {
		"Sur 100 fois où votre annonce pouvait s’afficher dans la recherche Google, combien de fois elle est vraiment apparue. Le reste a été perdu parce que le budget était épuisé, ou parce que des concurrents étaient mieux classés (enchère et qualité de l’annonce).",
		"Out of 100 times your ad could have shown in Google Search, how often it really did. The rest was lost because the budget had run out, or because competitors ranked higher (bid and ad quality).",
	},
	"hint.gads_devices": {
		"Sur quels appareils les internautes cliquent sur vos annonces. La page d’arrivée doit être irréprochable sur l’appareil dominant.",
		"The devices people use when they click your ads. The landing page must be flawless on the main one.",
	},
	"hint.table_gads": {
		"Une ligne par élément, la plus grosse dépense en premier. Regardez surtout le coût par résultat : plus il est bas, plus le budget est efficace. Une dépense élevée sans résultat est à revoir.",
		"One line per item, the biggest spend first. Look at the cost per conversion above all: the lower it is, the better the budget works. A high spend without results needs a review.",
	},
	"hint.table_gads_keywords": {
		"Les mots que vous achetez. La qualité est une note de Google de 1 à 10 : une note élevée fait baisser le prix du clic.",
		"The words you buy. Quality is a Google score from 1 to 10: a high score lowers the price of a click.",
	},
	"hint.table_gads_terms": {
		"Repérez les recherches sans rapport avec votre activité : ajoutées en « mots-clés à exclure », elles ne coûteront plus rien. Google masque les recherches trop rares.",
		"Spot the searches unrelated to your business: once added as “negative keywords”, they stop costing money. Google hides searches that are too rare.",
	},
}

// gadsGlossary are the glossary terms about Google Ads.
var gadsGlossary = []struct {
	key            string
	termFR, termEN string
	defFR, defEN   string
}{
	{"gads", "Google Ads", "Google Ads",
		"Régie publicitaire de Google. Vous fixez un budget et vos annonces s’affichent dans la recherche, sur YouTube ou sur des sites partenaires ; vous payez en général à chaque clic.",
		"Google’s advertising platform. You set a budget and your ads show in search results, on YouTube or on partner websites; you usually pay for each click."},
	{"gads_conversion", "Conversion (publicité)", "Conversion (ads)",
		"Action utile réalisée après un clic sur une annonce : achat, formulaire, appel… C’est vous qui choisissez les actions à compter dans Google Ads.",
		"A useful action done after clicking an ad: purchase, form, call… You choose which actions to count in Google Ads."},
	{"gads_cpc", "Coût par clic (CPC)", "Cost per click (CPC)",
		"Prix moyen payé pour un clic sur une annonce : le budget dépensé divisé par le nombre de clics.",
		"Average price paid for one click on an ad: the amount spent divided by the number of clicks."},
	{"gads_cpa", "Coût par conversion (CPA)", "Cost per conversion (CPA)",
		"Budget dépensé divisé par le nombre de conversions. Il doit rester inférieur à ce que vous rapporte un client.",
		"Amount spent divided by the number of conversions. It should stay below what a customer earns you."},
	{"gads_roas", "Retour sur dépense publicitaire (ROAS)", "Return on ad spend (ROAS)",
		"Ventes attribuées aux annonces divisées par leur coût. Un ROAS de 4 signifie que les ventes valent quatre fois le budget dépensé, avant de déduire le coût des produits.",
		"Sales attributed to the ads divided by their cost. A ROAS of 4 means the sales are worth four times the amount spent, before the cost of the products."},
	{"gads_impression_share", "Taux d’impressions", "Impression share",
		"Part des affichages obtenus par vos annonces parmi tous ceux qu’elles pouvaient obtenir. Le reste est perdu faute de budget ou à cause d’un classement insuffisant.",
		"Share of impressions your ads received out of all those they could have received. The rest is lost because of the budget or a low ad rank."},
}

// GadsGlossaryKeys lists the glossary keys about Google Ads (shown only when
// the report has Google Ads data).
var GadsGlossaryKeys = map[string]bool{}

func init() {
	for k, v := range gadsMessages {
		if _, dup := messages[k]; dup {
			catalogDuplicates = append(catalogDuplicates, k)
		}
		messages[k] = v
	}
	// The advertising terms come before "indexing", like the other optional
	// sources.
	at := len(glossary)
	for i, g := range glossary {
		if g.key == "indexing" {
			at = i
			break
		}
	}
	merged := append(glossary[:at:at], gadsGlossary...)
	glossary = append(merged, glossary[at:]...)
	for _, g := range gadsGlossary {
		GadsGlossaryKeys[g.key] = true
	}
}
