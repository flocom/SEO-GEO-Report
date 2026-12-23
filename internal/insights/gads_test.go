package insights

import (
	"strings"
	"testing"

	"github.com/flocom/SEO-GEO-Report/internal/model"
)

func gadsTexts(lang string, ga *model.GoogleAds) string {
	r := &model.Report{Meta: model.Meta{Language: lang, Currency: "EUR"}, GoogleAds: ga}
	r.Normalize()
	w := &writer{lang: r.Lang(), currency: "EUR"}
	gadsInsights(w, r.GoogleAds)
	var out []string
	for _, in := range w.out {
		out = append(out, string(in.Tone)+": "+in.Text)
	}
	// French typography uses no-break spaces: plain ones are easier to test.
	return strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(strings.Join(out, "\n"))
}

func mp(c, p float64) *model.Metric { return &model.Metric{Current: c, Previous: model.F(p)} }

func TestGadsInsights(t *testing.T) {
	ga := func() *model.GoogleAds {
		return &model.GoogleAds{
			Totals: model.GadsTotals{Clicks: mp(1000, 900), Cost: mp(500, 480), Conversions: mp(50, 40), ConversionValue: mp(2000, 1500), LostISBudget: &model.Metric{Current: 20}},
			SearchTerms: []model.GadsRow{
				{Key: "rotin 100%", Clicks: 100, Cost: 60, Conversions: 9}, {Key: "pas cher %d", Clicks: 40, Cost: 25}, {Key: "gratuit", Clicks: 20, Cost: 12}, {Key: "rare", Clicks: 1, Cost: 0.5},
			},
		}
	}
	for lang, want := range map[string][]string{
		"fr": {"positive: Vos annonces Google Ads rapportent plus : 50 conversions (+25 %) pour 500 € dépensés.",
			"positive: Chaque conversion Google Ads coûte moins cher : 10 € contre 12 €",
			"Pour 1 € dépensé dans Google Ads, les annonces rapportent 4,00 € de ventes.",
			"negative: Dépense sans résultat dans Google Ads : 37 € sur 2 recherches sans aucune conversion (surtout « pas cher %d »), à exclure",
			"neutral: Vos annonces ont manqué 20 % des affichages possibles"},
		"en": {"positive: Your Google Ads bring more: 50 conversions (+25%) for €500 spent.", "Each Google Ads conversion costs less: €10 vs €12",
			"For every €1 spent on Google Ads, the ads bring in €4.00 of sales.", "€37 on 2 search terms with no conversion (mostly “pas cher %d”), exclude", "missed 20% of the possible impressions"},
	} {
		got := gadsTexts(lang, ga())
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in:\n%s", lang, w, got)
			}
		}
	}

	// Conversions tracked, none recorded.
	got := gadsTexts("fr", &model.GoogleAds{Totals: model.GadsTotals{Clicks: &model.Metric{Current: 80}, Cost: &model.Metric{Current: 40}, Conversions: &model.Metric{}}})
	if !strings.Contains(got, "Aucune conversion enregistrée") || !strings.Contains(got, "ont rapporté 80 clics") {
		t.Errorf("no conversion:\n%s", got)
	}
	// Conversions unknown: nothing is said about them.
	got = gadsTexts("fr", &model.GoogleAds{Campaigns: []model.GadsRow{{Key: "A", Clicks: 80, Cost: 40}}})
	if strings.Contains(got, "onversion") {
		t.Errorf("unknown conversions:\n%s", got)
	}
	// Ads that earn less than they cost.
	got = gadsTexts("en", &model.GoogleAds{Totals: model.GadsTotals{Clicks: mp(10, 10), Cost: mp(100, 100), Conversions: mp(2, 2), ConversionValue: mp(40, 40)}})
	if !strings.Contains(got, "negative: Google Ads earn less than they cost: €0.40 of sales per €1 spent.") {
		t.Errorf("low ROAS:\n%s", got)
	}
}

func TestGadsKPITones(t *testing.T) {
	r := &model.Report{GoogleAds: &model.GoogleAds{Totals: model.GadsTotals{Clicks: mp(100, 100), Cost: mp(200, 100), Conversions: mp(10, 10)}}}
	r.Normalize()
	a := Analyze(r)
	for k, want := range map[string]Tone{KeyGadsCost: Neutral, KeyGadsCPC: Negative, KeyGadsCostPerConv: Negative, KeyGadsConversions: Neutral} {
		if a.KPIs[k].Tone != want {
			t.Errorf("%s: %+v, want %s", k, a.KPIs[k], want)
		}
	}
	// The progress index follows the results, not the spend.
	if a.Progress == nil || *a.Progress != 50 {
		t.Errorf("progress: %v", a.Progress)
	}
}

// stripGadsPrevious removes every comparison value.
func stripGadsPrevious(ga *model.GoogleAds) {
	t := &ga.Totals
	for _, m := range []*model.Metric{t.Clicks, t.Impressions, t.Cost, t.Conversions, t.ConversionValue, t.ImpressionShare, t.LostISBudget, t.LostISRank} {
		if m != nil {
			m.Previous = nil
		}
	}
	ga.PreviousDaily = nil
	for _, rows := range [][]model.GadsRow{ga.Campaigns, ga.AdGroups, ga.Keywords, ga.SearchTerms, ga.Devices} {
		for i := range rows {
			r := &rows[i]
			r.PrevClicks, r.PrevImpressions, r.PrevCost, r.PrevConversions, r.PrevConversionValue = nil, nil, nil, nil, nil
		}
	}
}
