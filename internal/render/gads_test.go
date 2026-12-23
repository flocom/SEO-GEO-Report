package render

import (
	"slices"
	"strings"
	"testing"

	"github.com/flocom/SEO-GEO-Report/internal/example"
	"github.com/flocom/SEO-GEO-Report/internal/model"
)

func sectionHTML(s, id string) string {
	i := strings.Index(s, `id="`+id+`"`)
	if i < 0 {
		return ""
	}
	return s[i : i+strings.Index(s[i:], "</section>")]
}

func TestGoogleAdsSection(t *testing.T) {
	for _, lang := range []string{"fr", "en"} {
		s := mustRender(t, example.Demo(lang), Options{})
		ids := sectionIDs(s)
		if i := slices.Index(ids, "sec-google_ads"); i < 0 || ids[i-1] != "sec-business_profile" || ids[i+1] != "sec-geo" {
			t.Fatalf("%s: google_ads section misplaced in %v", lang, ids)
		}
		sec := sectionHTML(s, "sec-google_ads")
		for _, w := range map[string][]string{
			"fr": {"Google Ads (publicité)", "Budget publicitaire dépensé", "Clics sur les annonces par jour", "Budget dépensé par jour", "Dépense par type de campagne", "Conversions par campagne",
				"Présence face aux concurrents", "Perdus faute de budget", "Clics par appareil", "Détail des campagnes", "Mots-clés achetés", "Recherches qui ont déclenché vos annonces", "ROAS", "9 / 10", "sans aucune conversion"},
			"en": {"Google Ads (advertising)", "Ad budget spent", "Daily ad clicks", "Daily spend", "Spend by campaign type", "Conversions by campaign", "Presence against competitors", "Lost to budget",
				"Clicks by device", "Campaign details", "Keywords bought", "Searches that triggered your ads", "with no conversion"},
		}[lang] {
			if !strings.Contains(sec, w) {
				t.Errorf("%s: google_ads section misses %q", lang, w)
			}
		}
		// Part 1: the ads take the eighth card, and a row in the scorecard.
		kpis := sectionHTML(s, "sec-kpis")
		if !strings.Contains(kpis, `class="kpi-grid bal n-8 big"`) || !strings.Contains(kpis, map[string]string{"fr": "Résultats de la publicité", "en": "Results from ads"}[lang]) {
			t.Errorf("%s: key indicators should hold the ads card, on one row", lang)
		}
		if !strings.Contains(sectionHTML(s, "sec-summary"), map[string]string{"fr": "Publicité Google", "en": "Google advertising"}[lang]) {
			t.Errorf("%s: no scorecard row", lang)
		}
		if !strings.Contains(sectionHTML(s, "sec-glossary"), "ROAS") {
			t.Errorf("%s: glossary misses the advertising terms", lang)
		}
	}
}

func TestGoogleAdsAbsentOrHidden(t *testing.T) {
	r := example.Demo("en")
	r.GoogleAds = nil
	s := mustRender(t, r, Options{})
	if strings.Contains(s, `id="sec-google_ads"`) || strings.Contains(s, "Results from ads") || strings.Contains(s, "ROAS") || strings.Contains(s, "Google advertising") {
		t.Error("no Google Ads data: no section, no card, no scorecard row, no glossary terms")
	}
	r = example.Demo("en")
	r.Options = &model.Options{HideSections: []string{"google_ads"}}
	if s := mustRender(t, r, Options{}); strings.Contains(s, `id="sec-google_ads"`) || strings.Contains(s, "Google advertising") {
		t.Error("google_ads section should be hidden")
	}
	if s := mustRender(t, &model.Report{Meta: r.Meta, SearchConsole: r.SearchConsole, GoogleAds: &model.GoogleAds{}}, Options{}); strings.Contains(s, `id="sec-google_ads"`) || strings.Contains(s, "ROAS") {
		t.Error("empty google_ads: no section")
	}
}

func TestGoogleAdsOnlyAndPartial(t *testing.T) {
	full := example.Demo("fr")
	s := mustRender(t, &model.Report{Meta: full.Meta, GoogleAds: full.GoogleAds}, Options{})
	if !strings.Contains(s, `id="sec-google_ads"`) || strings.Contains(s, `id="sec-search_console"`) || !strings.Contains(s, `id="sec-kpis"`) {
		t.Errorf("ads-only report: sections %v", sectionIDs(s))
	}
	// Part 1 keeps the essential cards; the details stay in the section.
	if k := sectionHTML(s, "sec-kpis"); strings.Contains(k, "Taux de conversion") || !strings.Contains(k, "Prix d’un résultat") {
		t.Error("ads-only report: unexpected part 1 cards")
	}

	evil := `<script>alert("x")</script>`
	rows := []model.GadsRow{{Key: evil, Type: evil, Campaign: evil, MatchType: evil, Clicks: 6, Cost: 3}, {Key: "B", Clicks: 4}}
	for name, ga := range map[string]*model.GoogleAds{
		"totals":       {Totals: model.GadsTotals{Cost: &model.Metric{Current: 12.5}}},
		"campaigns":    {Campaigns: rows},
		"no cost":      {Campaigns: []model.GadsRow{{Key: "A", Clicks: 3, Impressions: 30}, {Key: "B", Clicks: 1}}},
		"ad groups":    {AdGroups: rows},
		"keywords":     {Keywords: rows},
		"search terms": {SearchTerms: rows},
		"devices":      {Devices: rows},
		"daily":        {Daily: []model.GadsDailyPoint{{Date: "2026-07-01", Clicks: 3, Cost: 1}, {Date: "2026-07-02", Clicks: 5, Cost: 2}}},
		"share":        {Totals: model.GadsTotals{ImpressionShare: &model.Metric{Current: 40}}},
	} {
		s := mustRender(t, &model.Report{Meta: full.Meta, GoogleAds: ga}, Options{})
		if !strings.Contains(s, `id="sec-google_ads"`) {
			t.Errorf("%s: section missing", name)
		}
		if strings.Contains(s, evil) {
			t.Errorf("%s: unescaped data in output", name)
		}
	}
}
