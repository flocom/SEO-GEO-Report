package importer

import (
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/flocom/SEO-GEO-Report/internal/model"
)

func prevOf(m *model.Metric) float64 {
	if m == nil || m.Previous == nil {
		return -1
	}
	return *m.Previous
}

const gadsCampaignsEN = `Campaign report
"July 1, 2026 - September 28, 2026"
Campaign status,Campaign,Budget,Status,Campaign type,Currency code,Impr.,Impr. (Comparison),Impr. (Change %),Clicks,Clicks (Comparison),Avg. CPC,Cost,Cost (Comparison),Conversions,Conversions (Comparison),Conv. rate,Cost / conv.,Conv. value,Conv. value (Comparison),Conv. value / cost,Search impr. share,Search lost IS (budget),Search lost IS (rank)
Enabled,Brand,10.00,Eligible,Search,EUR,"10,000","8,000",25.00%,"1,200","1,000",0.25,300.00,250.00,60.00,50.00,5.00%,5.00,"6,000.00","5,000.00",20.00,90%,1%,9%
Enabled,"PMax, all products",30.00,Eligible,Performance Max,EUR,"90,000", --,--,"1,800", --,0.67,"1,200.50", --,40.00, --,2.22%,30.01,"4,802.00", --,4.00, --, --, --
Paused,Old campaign,5.00,Paused,Display,EUR,0,0, --,0,0, --,0.00,0.00,0.00,0.00,0.00%, --,0.00,0.00, --, --, --, --
Total: Campaigns, --, --, --, --,EUR,"100,000","8,000",,"3,000","1,000",0.50,"1,500.50",250.00,100.00,50.00,,,"10,802.00","5,000.00",,62%,21%,17%
Total: Account, --,40.00, --, --,EUR,"100,500","8,500",,"3,010","1,010",0.50,"1,505.00",255.00,101.00,51.00,,,"10,900.00","5,050.00",,62%,21%,17%
`

func TestParseGadsCampaigns(t *testing.T) {
	ga, res, err := ParseGadsCSV([]byte(gadsCampaignsEN), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Kind != GadsCampaigns || res.Rows != 2 || len(ga.Campaigns) != 2 {
		t.Fatalf("result %+v, %d campaigns", res, len(ga.Campaigns))
	}
	// Sorted by cost; a campaign that did not exist before had no activity.
	pmax, brand := ga.Campaigns[0], ga.Campaigns[1]
	if pmax.Key != "PMax, all products" || pmax.Type != "Performance Max" || pmax.Cost != 1200.5 || pmax.Clicks != 1800 || pmax.PrevClicks == nil || *pmax.PrevClicks != 0 {
		t.Errorf("pmax: %+v", pmax)
	}
	if brand.Clicks != 1200 || *brand.PrevClicks != 1000 || brand.Conversions != 60 || *brand.PrevCost != 250 || brand.ConversionValue != 6000 || brand.Impressions != 10000 {
		t.Errorf("brand: %+v", brand)
	}
	// The account row wins over the sum of the rows.
	tt := ga.Totals
	if tt.Clicks.Current != 3010 || prevOf(tt.Clicks) != 1010 || tt.Cost.Current != 1505 || tt.Conversions.Current != 101 || prevOf(tt.ConversionValue) != 5050 {
		t.Errorf("totals: clicks %+v cost %+v", tt.Clicks, tt.Cost)
	}
	if tt.ImpressionShare.Current != 62 || tt.LostISBudget.Current != 21 || tt.LostISRank.Current != 17 {
		t.Errorf("impression share: %+v %+v %+v", tt.ImpressionShare, tt.LostISBudget, tt.LostISRank)
	}

	// A daily table without comparison keeps the progress already known, and
	// one with other figures replaces them.
	same := "Day,Clicks,Cost\n2026-07-01,1500,700\n2026-07-02,1510,805\n"
	if ga, _, err = ParseGadsCSV([]byte(same), "", ga); err != nil || prevOf(ga.Totals.Clicks) != 1010 {
		t.Errorf("same figures without comparison: %v %+v", err, ga.Totals.Clicks)
	}
	if ga, _, err = ParseGadsCSV([]byte("Day,Clicks,Cost\n2026-07-01,10,7\n2026-07-02,10,8\n"), "", ga); err != nil || ga.Totals.Clicks.Current != 20 || ga.Totals.Clicks.Previous != nil {
		t.Errorf("other figures: %v %+v", err, ga.Totals.Clicks)
	}
}

func TestParseGadsFrench(t *testing.T) {
	csv := "Rapport sur les termes de recherche\n1 juillet 2026 - 28 septembre 2026\n" +
		"Terme de recherche;Type de correspondance;Ajouté/Exclu;Campagne;Groupe d'annonces;Clics;Impr.;CTR;CPC moy.;Coût;Conversions;Coût/conv.;Valeur de conv.\n" +
		"suspension rotin;Expression exacte;Ajouté;Search;Rotin;1 240;12 300;10,08 %;0,42 €;520,80 €;31,00;16,80 €;4 030,50 €\n" +
		"lampe gratuite;Requête large;Aucun;Search;Rotin;85;900;9,44 %;0,60 €;51,00 €;0,00;0,00 €;0,00 €\n" +
		"Total : Termes de recherche;;;;;1 325;13 200;;;571,80 €;31,00;;4 030,50 €\n"
	ga, res, err := ParseGadsCSV([]byte(csv), "", nil)
	if err != nil || res.Kind != GadsSearchTerms || len(ga.SearchTerms) != 2 {
		t.Fatalf("%v %+v", err, res)
	}
	r := ga.SearchTerms[0]
	if r.Key != "suspension rotin" || r.Clicks != 1240 || r.Impressions != 12300 || r.Cost != 520.8 || r.Conversions != 31 || r.ConversionValue != 4030.5 || r.Campaign != "Search" || r.MatchType != "Expression exacte" {
		t.Errorf("row: %+v", r)
	}
	// Search terms never cover the whole account.
	if !ga.Totals.IsEmpty() {
		t.Errorf("search terms must not set the totals: %+v", ga.Totals)
	}

	kw := "Mot clé;Type de correspondance;Niveau de qualité;Clics;Coût\nluminaire;Requête large;7;10;5,5\n"
	if ga, res, err = ParseGadsCSV([]byte(kw), "", ga); err != nil || res.Kind != GadsKeywords || ga.Keywords[0].QualityScore != 7 || len(ga.SearchTerms) != 2 {
		t.Errorf("keywords: %v %+v", err, ga)
	}
	dev := "Appareil;Clics;Impr.;Coût\nTéléphones mobiles;70;700;30\nOrdinateurs;30;300;20\n"
	if ga, res, err = ParseGadsCSV([]byte(dev), "", ga); err != nil || res.Kind != GadsDevices || ga.Totals.Clicks.Current != 100 || ga.Totals.Conversions != nil {
		t.Errorf("devices: %v %+v", err, ga.Totals)
	}
}

func TestParseGadsDaily(t *testing.T) {
	// Campaign table segmented by day: rows of the same day are added up.
	csv := "Day,Campaign,Clicks,Clicks (Previous period),Cost,Conversions\n" +
		"2026-07-02,A,5,4,2.10,0\n2026-07-01,A,10,8,3.10,0\n2026-07-01,B,1,2,0.20,0\nTotal: Account,,16,14,5.40,0\n"
	ga, res, err := ParseGadsCSV([]byte(csv), "", nil)
	if err != nil || res.Kind != GadsDaily || res.Rows != 2 || res.PreviousDays != 2 {
		t.Fatalf("%v %+v", err, res)
	}
	if d := ga.Daily[0]; d.Date != "2026-07-01" || d.Clicks != 11 || d.Cost != 3.3 {
		t.Errorf("daily: %+v", ga.Daily)
	}
	if d := ga.PreviousDaily[0]; d.Date != "2026-06-29" || d.Clicks != 10 {
		t.Errorf("previous daily: %+v", ga.PreviousDaily)
	}
	// Conversions are tracked, there were none.
	if c := ga.Totals.Conversions; c == nil || c.Current != 0 {
		t.Errorf("conversions: %+v", c)
	}
	// The same file read as campaigns.
	if ga, _, err = ParseGadsCSV([]byte(csv), "campaigns", nil); err != nil || len(ga.Campaigns) != 2 || ga.Campaigns[0].Clicks != 15 || *ga.Campaigns[0].PrevClicks != 12 {
		t.Errorf("as campaigns: %v %+v", err, ga)
	}
	// Overview chart dates.
	if ga, _, err = ParseGadsCSV([]byte("Date,Clicks\n\"Wed, Jul 1, 2026\",3\n\"Thu, Jul 2, 2026\",4\n"), "", nil); err != nil || len(ga.Daily) != 2 || ga.Daily[1].Date != "2026-07-02" {
		t.Errorf("weekday dates: %v %+v", err, ga)
	}
}

// Excel downloads are tab separated UTF-16 files; empty cells stay in place.
func TestParseGadsUTF16Tabs(t *testing.T) {
	txt := "Ad group report\nJuly 1, 2026 - July 31, 2026\nAd group status\tAd group\tCampaign\tClicks\tCost\n\tLamps\tSearch\t12\t6.5\n"
	b := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(txt)) {
		b = append(b, byte(u), byte(u>>8))
	}
	ga, res, err := ParseGadsCSV(b, "", nil)
	if err != nil || res.Kind != GadsAdGroups || len(ga.AdGroups) != 1 {
		t.Fatalf("%v %+v", err, res)
	}
	if r := ga.AdGroups[0]; r.Key != "Lamps" || r.Campaign != "Search" || r.Clicks != 12 || r.Cost != 6.5 {
		t.Errorf("row: %+v", r)
	}
}

func TestGadsHeadersAndErrors(t *testing.T) {
	for h, want := range map[string]gadsCol{
		"Conv. value / cost": acNone, "Valeur conv./coût": acNone, "Cost / conv.": acNone, "Coût/conv.": acNone, "Avg. CPC": acNone, "CPC moy.": acNone,
		"Conv. value": acValue, "Valeur de conv.": acValue, "Conversions": acConversions, "All conv.": acNone, "Taux de conv.": acNone,
		"Cost": acCost, "Coût": acCost, "Impr.": acImpressions, "Impr. (Top) %": acNone, "Search impr. share": acImprShare,
		"Search top IS": acNone, "Search lost IS (rank)": acLostRank, "Search lost top IS (budget)": acNone,
		"Taux d'impr. sur le Réseau de Recherche": acImprShare, "Taux d'impr. perdues sur le Réseau de Recherche (budget)": acLostBudget,
		"Campaign status": acNone, "État de la campagne": acNone, "Campaign ID": acNone, "Type de campagne": acType, "Campagne": acCampaign,
		"Bid strategy type": acNone, "Search keyword match type": acMatchType, "Search keyword": acKeyword, "Quality Score": acQuality,
		"Clicks (Change %)": acNone, "Invalid clicks": acNone, "Interactions": acNone, "Currency code": acNone, "Day": acDate, "Day of the week": acNone,
	} {
		if got := classifyGadsHeader(fold(h)); got != want {
			t.Errorf("classifyGadsHeader(%q) = %d, want %d", h, got, want)
		}
	}
	for name, want := range map[string]GadsKind{"Search terms report.csv": GadsSearchTerms, "Rapport_Mots-clés.csv": GadsKeywords, "Time_series_chart.csv": GadsDaily, "Campagnes.csv": GadsCampaigns, "export.csv": ""} {
		if got := GuessGadsKind(name); got != want {
			t.Errorf("GuessGadsKind(%q) = %q, want %q", name, got, want)
		}
	}
	for _, bad := range []string{"", "foo,bar\n1,2\n", "Campaign,Status\nA,Enabled\n"} {
		if _, _, err := ParseGadsCSV([]byte(bad), "", nil); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
	if _, _, err := ParseGadsCSV([]byte("Campaign,Clicks\nA,1\n"), "devices", nil); err == nil || !strings.Contains(err.Error(), "devices") {
		t.Errorf("wrong kind: %v", err)
	}
}
