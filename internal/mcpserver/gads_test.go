package mcpserver

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// Google Ads data from set_google_ads (merge / append) and CSV imports, then
// validation, summary and rendering.
func TestGoogleAdsTools(t *testing.T) {
	svc := newService(t)
	cs := connect(t, svc)
	meta := map[string]any{"site_name": "Shop", "language": "fr", "period": map[string]string{"start": "2026-07-01", "end": "2026-07-03"}}
	id := structured(t, call(t, cs, "create_report", map[string]any{"meta": meta}))["report_id"].(string)

	call(t, cs, "set_google_ads", map[string]any{"report_id": id, "google_ads": map[string]any{
		"totals": map[string]any{
			"clicks":      map[string]any{"current": 200, "previous": 150},
			"cost":        map[string]any{"current": 100, "previous": 90},
			"conversions": map[string]any{"current": 10, "previous": 6},
		},
		"search_terms": []map[string]any{{"key": "lampe", "clicks": 20, "cost": 9}},
	}})
	call(t, cs, "set_google_ads", map[string]any{"report_id": id, "mode": "append", "google_ads": map[string]any{
		"search_terms": []map[string]any{{"key": "applique", "clicks": 5, "cost": 2}},
	}})
	// A misleading file name is only a hint: the header decides.
	kw := call(t, cs, "import_google_ads_csv", map[string]any{"report_id": id, "file_name": "Campagnes.csv",
		"csv": "Rapport sur les mots clés\n1 juil. 2026 - 3 juil. 2026\nMot clé;Clics;Coût;Niveau de qualité\nluminaire;12;6,50 €;8\n"})
	if structured(t, kw)["kind"] != "keywords" {
		t.Errorf("import keywords: %s", text(kw))
	}
	rec, _ := svc.store.Get(id)
	ga := rec.Report.GoogleAds
	if ga == nil || ga.Totals.Clicks.Current != 200 || len(ga.SearchTerms) != 2 || len(ga.Keywords) != 1 || ga.Keywords[0].Cost != 6.5 {
		t.Fatalf("google ads data: %+v", ga)
	}

	if v := call(t, cs, "validate_report", map[string]any{"report_id": id}); !strings.Contains(text(v), "google_ads.totals") {
		t.Errorf("completeness should list google_ads: %s", text(v))
	}
	r := call(t, cs, "render_report", map[string]any{"report_id": id})
	for _, want := range []string{"Google Ads spend: 100 (previous 90", "Google Ads cost per conversion: 10 (previous 15"} {
		if !strings.Contains(text(r), want) {
			t.Errorf("render summary misses %q:\n%s", want, text(r))
		}
	}

	// Search terms alone: the tool says what is missing.
	id2 := structured(t, call(t, cs, "create_report", map[string]any{"meta": meta}))["report_id"].(string)
	res := call(t, cs, "import_google_ads_csv", map[string]any{"report_id": id2, "csv": "Search term,Clicks,Cost\nlamp,3,1.2\n"})
	if !strings.Contains(text(res), "totals are still empty") {
		t.Errorf("missing totals hint: %s", text(res))
	}
	bad, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "import_google_ads_csv", Arguments: map[string]any{"report_id": id2, "csv": "foo,bar\n1,2\n"}})
	if err != nil || !bad.IsError {
		t.Errorf("unknown CSV must be a tool error: %v %v", err, bad)
	}

	// The next period starts without the old figures.
	dup := call(t, cs, "duplicate_report", map[string]any{"report_id": id})
	if rec, ok := svc.store.Get(structured(t, dup)["report_id"].(string)); ok != nil || rec.Report.GoogleAds != nil {
		t.Errorf("duplicate keeps google_ads: %v", ok)
	}
}

func TestGoogleAdsGuide(t *testing.T) {
	c := CheckCompleteness(&model.Report{Meta: model.Meta{SiteName: "S"}})
	if !strings.Contains(strings.Join(c.Suggestions, "\n"), "set_google_ads") {
		t.Errorf("suggestions: %v", c.Suggestions)
	}
	g := GuideMarkdown(false, "en")
	for _, want := range []string{"import_google_ads_csv", "Put these numbers in `google_ads`", "never in micros"} {
		if !strings.Contains(g, want) {
			t.Errorf("guide misses %q", want)
		}
	}
	if !strings.Contains(Instructions, "set_google_ads") {
		t.Error("instructions must mention set_google_ads")
	}
}
