package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/flocom/SEO-GEO-Report/internal/importer"
	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// Google Ads tools: set_google_ads and import_google_ads_csv.

type gadsInput struct {
	ReportID  string          `json:"report_id" jsonschema:"Report id"`
	GoogleAds model.GoogleAds `json:"google_ads" jsonschema:"Google Ads data. In merge mode only the keys you send are replaced (e.g. send only search_terms)"`
	Mode      string          `json:"mode,omitempty" jsonschema:"merge (default): replace only the top-level keys you send; replace: replace the whole google_ads section; append: lists are appended to existing ones"`
}

type importGadsInput struct {
	ReportID string `json:"report_id" jsonschema:"Report id"`
	CSV      string `json:"csv" jsonschema:"Full raw text of ONE CSV file downloaded from Google Ads (campaigns, ad groups, keywords, search terms, devices, or a table segmented by day)"`
	Kind     string `json:"kind,omitempty" jsonschema:"campaigns, ad_groups, keywords, search_terms, devices or daily. Guessed from the header or file name when omitted"`
	FileName string `json:"file_name,omitempty" jsonschema:"Original file name (helps guessing the kind)"`
}

const gadsToolDesc = "Store Google Ads data supplied by the user (paid ads; this tool does not fetch anything). " +
	"Use it whenever the user gives Google Ads figures: never put them in a free-text section. " +
	"totals {clicks, impressions, cost, conversions, conversion_value, and optionally ctr, avg_cpc, conversion_rate, cost_per_conversion, roas, impression_share, lost_is_budget, lost_is_rank} as {current, previous} metrics: amounts in the report currency (never micros), percentages in percent, roas as a ratio (4.2 = 4.2 of sales per 1 spent); " +
	"totals are summed from daily, else campaigns, and the rates are computed when omitted; " +
	"daily / previous_daily [{date, clicks, impressions, cost, conversions, conversion_value}]; " +
	"campaigns [{key, type (Search, Shopping, Performance Max...), clicks, impressions, cost, conversions, conversion_value, prev_clicks, prev_cost, prev_conversions...}]; ad_groups (with campaign), keywords (with match_type, quality_score 1-10), search_terms and devices with the same fields. " +
	"Send conversions 0 when they are tracked but there were none; omit them when unknown. " +
	"Default mode merge replaces only the top-level keys you send. For raw CSV downloads use import_google_ads_csv instead."

func (s *Service) registerGadsTools(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "set_google_ads",
		Title:       "Set Google Ads data",
		Description: gadsToolDesc,
		InputSchema: relaxed[gadsInput]("google_ads"),
		Annotations: idempotent,
	}, s.toolSetGads)

	mcp.AddTool(srv, &mcp.Tool{
		Name:  "import_google_ads_csv",
		Title: "Import a Google Ads CSV",
		Description: "Parse the raw text of ONE CSV file downloaded from Google Ads and merge it into report.google_ads: campaigns, ad groups, search keywords, search terms, devices, or any table segmented by day (daily series). The title lines, the total rows and the comparison columns are handled (comparison values fill the previous period); the \"Total: Account\" row gives the totals and the impression share. French or English headers. " +
			"Call once per file. Use this when the user attaches or pastes the CSV files; otherwise use set_google_ads.",
		Annotations: idempotent,
	}, s.toolImportGads)
}

func (s *Service) toolSetGads(_ context.Context, req *mcp.CallToolRequest, in gadsInput) (*mcp.CallToolResult, any, error) {
	mode, err := checkMode(in.Mode, "merge", "replace", "append")
	if err != nil {
		return nil, nil, err
	}
	raw := rawArg(req, "google_ads")
	rec, err := s.update(in.ReportID, func(r *model.Report) error {
		var existing any
		if mode != "replace" && r.GoogleAds != nil {
			existing = r.GoogleAds
		}
		var ads model.GoogleAds
		if err := mergeObject(existing, raw, mode == "append", &ads); err != nil {
			return fmt.Errorf("google_ads: %w", err)
		}
		r.GoogleAds = &ads
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return s.savedText(rec, "Google Ads data"), nil, nil
}

func (s *Service) toolImportGads(_ context.Context, _ *mcp.CallToolRequest, in importGadsInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.CSV) == "" {
		return nil, nil, errors.New("csv is empty: pass the full text content of the CSV file")
	}
	kind := importer.GadsKind(strings.TrimSpace(in.Kind))
	if kind == "" && in.FileName != "" {
		kind = importer.GuessGadsKind(filepath.Base(in.FileName))
	}
	var res *importer.GadsResult
	var noTotals bool
	rec, err := s.update(in.ReportID, func(r *model.Report) error {
		ads, got, err := importer.ParseGadsCSV([]byte(in.CSV), kind, r.GoogleAds)
		if err != nil && kind != "" && in.Kind == "" {
			// The file name was only a hint: retry with the header alone.
			ads, got, err = importer.ParseGadsCSV([]byte(in.CSV), "", r.GoogleAds)
		}
		if err != nil {
			return fmt.Errorf("cannot parse the Google Ads CSV: %w", err)
		}
		r.GoogleAds, res = ads, got
		noTotals = !ads.HasPerformance()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	what := fmt.Sprintf("Google Ads %s table (%d rows", res.Kind, res.Rows)
	if res.PreviousDays > 0 {
		what += fmt.Sprintf(", %d comparison days", res.PreviousDays)
	}
	out := s.savedText(rec, what+")")
	if noTotals {
		out.Content[0].(*mcp.TextContent).Text += "\nGoogle Ads totals are still empty: import the campaigns table (or a table segmented by day), or send google_ads.totals (cost, clicks, impressions, conversions, conversion_value with previous values) with set_google_ads."
	}
	sc := out.StructuredContent.(map[string]any)
	sc["kind"], sc["rows"] = res.Kind, res.Rows
	return out, nil, nil
}

// gadsSummary adds the Google Ads figures to the render summary.
func gadsSummary(ads *model.GoogleAds, add func(key, label string, m *model.Metric)) {
	if ads == nil {
		return
	}
	t := ads.Totals
	add("gads.cost", "Google Ads spend", t.Cost)
	add("gads.clicks", "Google Ads clicks", t.Clicks)
	add("gads.conversions", "Google Ads conversions", t.Conversions)
	add("gads.cost_per_conversion", "Google Ads cost per conversion", t.CostPerConversion)
	add("gads.conversion_value", "Google Ads conversion value", t.ConversionValue)
	add("gads.roas", "Google Ads return on ad spend (ratio)", t.ROAS)
}

// gadsCompleteness checks the Google Ads parts of a report.
func gadsCompleteness(r *model.Report, check func(bool, string), c *Completeness) {
	ads := r.GoogleAds
	check(ads != nil && ads.HasPerformance(), "google_ads.totals (or daily / campaigns)")
	check(ads != nil && (len(ads.SearchTerms) > 0 || len(ads.Keywords) > 0), "google_ads.search_terms/keywords")
	if ads == nil {
		c.Suggestions = append(c.Suggestions, "If the site advertises on Google, its Google Ads downloads (campaigns, search terms, keywords, devices, daily figures) add a Google Ads section: set_google_ads or import_google_ads_csv. Never put Google Ads numbers in a free-text section.")
		return
	}
	if m, _ := ads.Headline(); m != nil && !m.HasPrevious() {
		c.Suggestions = append(c.Suggestions, "Add previous values to google_ads.totals (or previous_daily) so the progress of the ads can be shown.")
	}
}
