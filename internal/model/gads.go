package model

import (
	"fmt"
	"math"
)

// ---------------------------------------------------------------------------
// Google Ads

// GoogleAds holds Google Ads data: what the paid ads cost and what they
// brought (clicks, conversions, conversion value). It maps to the Campaigns,
// Ad groups, Keywords, Search terms and Devices tables of the Google Ads
// interface (or their CSV downloads). Every field is optional. Amounts are in
// the report currency (meta.currency).
type GoogleAds struct {
	Totals        GadsTotals       `json:"totals,omitempty" jsonschema:"Account totals over the period (all campaigns). Clicks, impressions, cost, conversions and conversion value are summed from daily, else campaigns, else devices when omitted; CTR, average CPC, conversion rate, cost per conversion and ROAS are computed"`
	Daily         []GadsDailyPoint `json:"daily,omitempty" jsonschema:"Daily figures for the analysed period (chronological)"`
	PreviousDaily []GadsDailyPoint `json:"previous_daily,omitempty" jsonschema:"Daily figures for the comparison period (dashed overlay)"`
	Campaigns     []GadsRow        `json:"campaigns,omitempty" jsonschema:"Performance by campaign (key = campaign name, type = Search, Shopping, Performance Max, Display, Video...)"`
	AdGroups      []GadsRow        `json:"ad_groups,omitempty" jsonschema:"Performance by ad group (key = ad group name, campaign = its campaign)"`
	Keywords      []GadsRow        `json:"keywords,omitempty" jsonschema:"Performance by keyword bought (key = keyword, match_type, quality_score 1 to 10)"`
	SearchTerms   []GadsRow        `json:"search_terms,omitempty" jsonschema:"Performance by search term: what people really typed before clicking the ad (key = search term)"`
	Devices       []GadsRow        `json:"devices,omitempty" jsonschema:"Performance by device (key = mobile, desktop, tablet, TV screens)"`
}

// GadsTotals are the headline Google Ads metrics. Every metric is optional.
type GadsTotals struct {
	Clicks            *Metric `json:"clicks,omitempty" jsonschema:"Clicks on the ads"`
	Impressions       *Metric `json:"impressions,omitempty" jsonschema:"Ad impressions"`
	CTR               *Metric `json:"ctr,omitempty" jsonschema:"Click-through rate in percent (4.2 = 4.2%). Computed from clicks and impressions when omitted"`
	Cost              *Metric `json:"cost,omitempty" jsonschema:"Amount spent, in the report currency (not in micros: the API's cost_micros must be divided by 1,000,000)"`
	AvgCPC            *Metric `json:"avg_cpc,omitempty" jsonschema:"Average cost per click. Computed from cost and clicks when omitted"`
	Conversions       *Metric `json:"conversions,omitempty" jsonschema:"Conversions (purchases, leads, calls...) as shown in the Conversions column. Send 0 when conversions are tracked but there were none; omit when unknown"`
	ConversionRate    *Metric `json:"conversion_rate,omitempty" jsonschema:"Conversions per click in percent. Computed when omitted"`
	CostPerConversion *Metric `json:"cost_per_conversion,omitempty" jsonschema:"Cost per conversion (CPA). Computed when omitted"`
	ConversionValue   *Metric `json:"conversion_value,omitempty" jsonschema:"Conversion value (revenue attributed to the ads), in the report currency"`
	ROAS              *Metric `json:"roas,omitempty" jsonschema:"Return on ad spend as a ratio, Google Ads 'Conv. value / cost' (4.2 = 4.20 earned per 1 spent, not 420). Computed when omitted"`
	ImpressionShare   *Metric `json:"impression_share,omitempty" jsonschema:"Search impression share in percent: share of the possible impressions the ads received"`
	LostISBudget      *Metric `json:"lost_is_budget,omitempty" jsonschema:"Search impression share lost because of the budget, in percent"`
	LostISRank        *Metric `json:"lost_is_rank,omitempty" jsonschema:"Search impression share lost because of the ad rank (bid and quality), in percent"`
}

// GadsDailyPoint is one day of Google Ads performance.
type GadsDailyPoint struct {
	Date            string  `json:"date" jsonschema:"YYYY-MM-DD"`
	Clicks          float64 `json:"clicks,omitempty"`
	Impressions     float64 `json:"impressions,omitempty"`
	Cost            float64 `json:"cost,omitempty"`
	Conversions     float64 `json:"conversions,omitempty"`
	ConversionValue float64 `json:"conversion_value,omitempty"`
}

// GadsRow is one row of a Google Ads table (campaign, ad group, keyword,
// search term or device).
type GadsRow struct {
	Key                 string   `json:"key" jsonschema:"Campaign, ad group, keyword, search term or device"`
	Campaign            string   `json:"campaign,omitempty" jsonschema:"Campaign of an ad group, keyword or search term"`
	Type                string   `json:"type,omitempty" jsonschema:"Campaign type: Search, Shopping, Performance Max, Display, Video, Demand Gen, App"`
	MatchType           string   `json:"match_type,omitempty" jsonschema:"Keyword match type: broad, phrase or exact"`
	QualityScore        float64  `json:"quality_score,omitempty" jsonschema:"Keyword quality score, 1 to 10"`
	Clicks              float64  `json:"clicks"`
	Impressions         float64  `json:"impressions,omitempty"`
	Cost                float64  `json:"cost,omitempty" jsonschema:"Amount spent, in the report currency"`
	Conversions         float64  `json:"conversions,omitempty"`
	ConversionValue     float64  `json:"conversion_value,omitempty"`
	PrevClicks          *float64 `json:"prev_clicks,omitempty" jsonschema:"Clicks in the comparison period"`
	PrevImpressions     *float64 `json:"prev_impressions,omitempty"`
	PrevCost            *float64 `json:"prev_cost,omitempty"`
	PrevConversions     *float64 `json:"prev_conversions,omitempty"`
	PrevConversionValue *float64 `json:"prev_conversion_value,omitempty"`
}

// base returns pointers to the additive metrics, from which the others are
// derived.
func (t *GadsTotals) base() [5]**Metric {
	return [5]**Metric{&t.Clicks, &t.Impressions, &t.Cost, &t.Conversions, &t.ConversionValue}
}

// IsEmpty reports whether no metric is given.
func (t *GadsTotals) IsEmpty() bool {
	for _, m := range []*Metric{t.Clicks, t.Impressions, t.CTR, t.Cost, t.AvgCPC, t.Conversions, t.ConversionRate,
		t.CostPerConversion, t.ConversionValue, t.ROAS, t.ImpressionShare, t.LostISBudget, t.LostISRank} {
		if m != nil {
			return false
		}
	}
	return true
}

// Update replaces the additive metrics by those of n (metrics missing from n
// are kept) and clears the rates derived from them, for Normalize to compute
// them again. A metric known with its comparison value is not replaced by the
// same figure without one: importing a table without comparison columns does
// not erase the progress already known.
func (t *GadsTotals) Update(n GadsTotals) {
	src := n.base()
	changed := false
	for i, dst := range t.base() {
		m := *src[i]
		if m == nil {
			continue
		}
		if old := *dst; old != nil && old.Previous != nil && m.Previous == nil &&
			math.Abs(old.Current-m.Current) <= math.Abs(m.Current)*0.01 {
			continue
		}
		c := *m
		*dst, changed = &c, true
	}
	if changed {
		t.CTR, t.AvgCPC, t.ConversionRate, t.CostPerConversion, t.ROAS = nil, nil, nil, nil, nil
	}
}

// derive computes the missing rates from the additive metrics.
func (t *GadsTotals) derive() {
	fill := func(dst **Metric, num, den *Metric, factor float64) {
		if *dst != nil || num == nil || den == nil || den.Current <= 0 {
			return
		}
		m := &Metric{Current: num.Current / den.Current * factor}
		if num.Previous != nil && den.Previous != nil && *den.Previous > 0 {
			m.Previous = F(*num.Previous / *den.Previous * factor)
		}
		*dst = m
	}
	fill(&t.CTR, t.Clicks, t.Impressions, 100)
	fill(&t.AvgCPC, t.Cost, t.Clicks, 1)
	fill(&t.ConversionRate, t.Conversions, t.Clicks, 100)
	fill(&t.CostPerConversion, t.Cost, t.Conversions, 1)
	fill(&t.ROAS, t.ConversionValue, t.Cost, 1)
}

// SumGadsRows sums the additive metrics of rows. A metric that is zero on
// every row is left out (not measured, rather than none); previous values
// are set when every row carries one.
func SumGadsRows(rows []GadsRow) GadsTotals {
	sum := func(cur func(*GadsRow) float64, prev func(*GadsRow) *float64) *Metric {
		m, p, allPrev := Metric{}, 0.0, len(rows) > 0
		for i := range rows {
			m.Current += cur(&rows[i])
			if v := prev(&rows[i]); v != nil {
				p += *v
			} else {
				allPrev = false
			}
		}
		if allPrev {
			m.Previous = F(p)
		}
		if m.Current == 0 && p == 0 {
			return nil
		}
		return &m
	}
	return GadsTotals{
		Clicks:          sum(func(r *GadsRow) float64 { return r.Clicks }, func(r *GadsRow) *float64 { return r.PrevClicks }),
		Impressions:     sum(func(r *GadsRow) float64 { return r.Impressions }, func(r *GadsRow) *float64 { return r.PrevImpressions }),
		Cost:            sum(func(r *GadsRow) float64 { return r.Cost }, func(r *GadsRow) *float64 { return r.PrevCost }),
		Conversions:     sum(func(r *GadsRow) float64 { return r.Conversions }, func(r *GadsRow) *float64 { return r.PrevConversions }),
		ConversionValue: sum(func(r *GadsRow) float64 { return r.ConversionValue }, func(r *GadsRow) *float64 { return r.PrevConversionValue }),
	}
}

// SumGadsDaily sums the additive metrics of the daily series; previous
// values come from the comparison series.
func SumGadsDaily(cur, prev []GadsDailyPoint) GadsTotals {
	sum := func(f func(GadsDailyPoint) float64) *Metric {
		c, p := 0.0, 0.0
		for _, d := range cur {
			c += f(d)
		}
		for _, d := range prev {
			p += f(d)
		}
		if c == 0 && p == 0 {
			return nil
		}
		m := &Metric{Current: c}
		if len(prev) > 0 {
			m.Previous = F(p)
		}
		return m
	}
	return GadsTotals{
		Clicks:          sum(func(d GadsDailyPoint) float64 { return d.Clicks }),
		Impressions:     sum(func(d GadsDailyPoint) float64 { return d.Impressions }),
		Cost:            sum(func(d GadsDailyPoint) float64 { return d.Cost }),
		Conversions:     sum(func(d GadsDailyPoint) float64 { return d.Conversions }),
		ConversionValue: sum(func(d GadsDailyPoint) float64 { return d.ConversionValue }),
	}
}

// Normalize fills the missing totals (from the daily series, else the
// campaigns, else the devices) and the derived rates. It is idempotent.
func (ga *GoogleAds) Normalize() {
	var sum GadsTotals
	sum.Update(SumGadsRows(ga.Devices))
	sum.Update(SumGadsRows(ga.Campaigns))
	sum.Update(SumGadsDaily(ga.Daily, ga.PreviousDaily))
	src := sum.base()
	for i, dst := range ga.Totals.base() {
		if *dst == nil {
			*dst = *src[i]
		}
	}
	ga.Totals.derive()
}

// HasPerformance reports whether account-level figures are known (as opposed
// to keywords or search terms only).
func (ga *GoogleAds) HasPerformance() bool {
	return ga != nil && (!ga.Totals.IsEmpty() || len(ga.Daily) > 0 || len(ga.Campaigns) > 0 || len(ga.Devices) > 0)
}

// IsEmpty reports whether there is no data at all.
func (ga *GoogleAds) IsEmpty() bool {
	return ga == nil || (!ga.HasPerformance() && len(ga.AdGroups) == 0 && len(ga.Keywords) == 0 && len(ga.SearchTerms) == 0)
}

// Headline returns the metric that sums up the ads: conversions when there
// are some (in either period), else clicks. Nil without figures.
func (ga *GoogleAds) Headline() (m *Metric, conversions bool) {
	if ga == nil {
		return nil, false
	}
	active := func(m *Metric) bool { return m != nil && (m.Current > 0 || (m.Previous != nil && *m.Previous > 0)) }
	switch {
	case active(ga.Totals.Conversions):
		return ga.Totals.Conversions, true
	case active(ga.Totals.Clicks):
		return ga.Totals.Clicks, false
	}
	return nil, false
}

func (ga *GoogleAds) warnings() (warnings []string) {
	const p = "google_ads"
	t := ga.Totals
	if t.Clicks != nil && t.Impressions != nil && t.Impressions.Current > 0 {
		if t.Clicks.Current > t.Impressions.Current {
			warnings = append(warnings, p+".totals: clicks are greater than impressions")
		}
		if t.CTR != nil && t.CTR.Current > 0 && t.CTR.Current < 1 && t.Clicks.Current/t.Impressions.Current*100 > 1 {
			warnings = append(warnings, p+".totals.ctr looks like a ratio: CTR must be in percent (4.2 = 4.2%)")
		}
	}
	if t.Clicks != nil && t.Clicks.Current > 0 && t.Cost != nil && t.Cost.Current/t.Clicks.Current > 50000 {
		warnings = append(warnings, p+".totals.cost looks like micros: divide the API's cost_micros by 1,000,000")
	}
	for _, x := range []struct {
		name string
		m    *Metric
	}{{"impression_share", t.ImpressionShare}, {"lost_is_budget", t.LostISBudget}, {"lost_is_rank", t.LostISRank}} {
		if x.m != nil && (x.m.Current < 0 || x.m.Current > 100) {
			warnings = append(warnings, fmt.Sprintf("%s.totals.%s must be a percentage between 0 and 100", p, x.name))
		}
	}
	if is := t.ImpressionShare; is != nil && is.Current > 0 && is.Current <= 1 {
		warnings = append(warnings, p+".totals.impression_share looks like a ratio: it must be in percent (62 = 62%)")
	}
	if main, _ := ga.Headline(); main != nil && main.Current > 0 && !main.HasPrevious() {
		warnings = append(warnings, p+".totals has no previous values: progress cannot be shown")
	}
	for _, k := range ga.Keywords {
		if k.QualityScore < 0 || k.QualityScore > 10 {
			warnings = append(warnings, fmt.Sprintf("%s.keywords %q: quality_score must be between 1 and 10", p, k.Key))
			break
		}
	}
	return warnings
}
