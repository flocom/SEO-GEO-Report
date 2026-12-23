package model

import (
	"math"
	"strings"
	"testing"
)

func near(m *Metric, cur, prev float64) bool {
	return m != nil && m.Previous != nil && math.Abs(m.Current-cur) < 1e-6 && math.Abs(*m.Previous-prev) < 1e-6
}

func TestGoogleAdsNormalize(t *testing.T) {
	ga := &GoogleAds{
		Daily:         []GadsDailyPoint{{Date: "2026-07-01", Clicks: 60, Impressions: 1000, Cost: 30, Conversions: 2}, {Date: "2026-07-02", Clicks: 40, Impressions: 1000, Cost: 20, Conversions: 3}},
		PreviousDaily: []GadsDailyPoint{{Date: "2026-06-29", Clicks: 50, Impressions: 1000, Cost: 40, Conversions: 4}},
		// The value is only known per campaign.
		Campaigns: []GadsRow{{Key: "A", Clicks: 100, Cost: 50, ConversionValue: 200, PrevConversionValue: F(100)}},
	}
	for range 2 { // idempotent
		ga.Normalize()
		tt := ga.Totals
		if !near(tt.Clicks, 100, 50) || !near(tt.Cost, 50, 40) || !near(tt.CTR, 5, 5) || !near(tt.AvgCPC, 0.5, 0.8) ||
			!near(tt.ConversionRate, 5, 8) || !near(tt.CostPerConversion, 10, 10) || !near(tt.ConversionValue, 200, 100) || !near(tt.ROAS, 4, 2.5) {
			t.Errorf("totals: %+v", tt)
		}
	}

	// Totals given by the user win; nothing is divided by zero.
	ga = &GoogleAds{Totals: GadsTotals{Clicks: &Metric{Current: 7}, Cost: &Metric{Current: 3}, Conversions: &Metric{}}, Campaigns: []GadsRow{{Key: "A", Clicks: 3}}}
	ga.Normalize()
	if ga.Totals.Clicks.Current != 7 || ga.Totals.CostPerConversion != nil || ga.Totals.CTR != nil || ga.Totals.ROAS != nil {
		t.Errorf("given totals: %+v", ga.Totals)
	}
	if m, conv := ga.Headline(); m == nil || conv || m.Current != 7 {
		t.Errorf("headline without conversions: %+v %v", m, conv)
	}

	// Rows without conversions: unknown, not zero.
	ga = &GoogleAds{Campaigns: []GadsRow{{Key: "A", Clicks: 3}, {Key: "B", Clicks: 4, PrevClicks: F(1)}}}
	ga.Normalize()
	if ga.Totals.Conversions != nil || ga.Totals.Clicks.Current != 7 || ga.Totals.Clicks.Previous != nil {
		t.Errorf("rows: %+v", ga.Totals)
	}
	var none *GoogleAds
	if !none.IsEmpty() || none.HasPerformance() || !(&GoogleAds{}).IsEmpty() || ga.IsEmpty() {
		t.Error("IsEmpty / HasPerformance")
	}
	if m, _ := none.Headline(); m != nil {
		t.Error("nil headline")
	}
}

func TestGoogleAdsValidate(t *testing.T) {
	r := &Report{Meta: Meta{SiteName: "S", Period: Period{Start: "2026-07-01", End: "2026-07-31"}}, GoogleAds: &GoogleAds{
		Totals: GadsTotals{Clicks: &Metric{Current: 100}, Impressions: &Metric{Current: 90}, Cost: &Metric{Current: 52_000_000},
			ImpressionShare: &Metric{Current: 0.6}, LostISRank: &Metric{Current: 140}},
		Keywords: []GadsRow{{Key: "k", QualityScore: 70}},
	}}
	r.Normalize()
	errs, warns := r.Validate()
	if len(errs) > 0 {
		t.Errorf("errors: %v", errs)
	}
	all := strings.Join(warns, "\n")
	for _, w := range []string{"clicks are greater than impressions", "looks like micros", "impression_share looks like a ratio", "lost_is_rank must be a percentage", "quality_score", "google_ads.totals has no previous values"} {
		if !strings.Contains(all, w) {
			t.Errorf("missing warning %q in:\n%s", w, all)
		}
	}
	if i, j := sectionIndex("business_profile"), sectionIndex("google_ads"); i < 0 || j != i+1 || SectionIDs[j+1] != "geo" {
		t.Errorf("google_ads must follow business_profile: %v", SectionIDs)
	}
	// Ads alone are enough data.
	r = &Report{Meta: r.Meta, GoogleAds: &GoogleAds{Totals: GadsTotals{Clicks: &Metric{Current: 10, Previous: F(8)}}}}
	r.Normalize()
	if _, warns := r.Validate(); len(warns) != 0 {
		t.Errorf("warnings: %v", warns)
	}
}
