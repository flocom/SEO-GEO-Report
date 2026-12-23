package render

import (
	"html/template"
	"math"
	"strings"

	"github.com/flocom/SEO-GEO-Report/internal/charts"
	"github.com/flocom/SEO-GEO-Report/internal/i18n"
	"github.com/flocom/SEO-GEO-Report/internal/insights"
	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// ---------------------------------------------------------------------------
// Google Ads (paid ads)

func gadsSeries(pts []model.GadsDailyPoint, f func(model.GadsDailyPoint) float64) []float64 {
	out := make([]float64, 0, len(pts))
	for _, p := range pts {
		out = append(out, f(p))
	}
	return out
}

func gadsDates(pts []model.GadsDailyPoint) []string {
	out := make([]string, len(pts))
	for i, p := range pts {
		out[i] = p.Date
	}
	return out
}

func gadsClicks(p model.GadsDailyPoint) float64      { return p.Clicks }
func gadsCost(p model.GadsDailyPoint) float64        { return p.Cost }
func gadsConversions(p model.GadsDailyPoint) float64 { return p.Conversions }

// gadsKPIs builds the Google Ads cards: spend, clicks, what the clicks cost
// and what they brought.
func (b *builder) gadsKPIs() []kpiCard {
	ga := b.r.GoogleAds
	if ga == nil {
		return nil
	}
	t := ga.Totals
	dates := gadsDates(ga.Daily)
	pct := func(v float64) string { return i18nPct2(b, v) }
	roas := func(v float64) string { return b.dec(v, 1) }
	var cards []kpiCard
	add := func(key, label string, m *model.Metric, f func(float64) string, daily func(model.GadsDailyPoint) float64) {
		if m == nil {
			return
		}
		d := b.deltaRel(*m, false, f)
		if key == insights.KeyGadsCTR || key == insights.KeyGadsConversionRate {
			d = b.deltaPts(*m)
		}
		c := b.card(key, label, f(m.Current), m, f, d)
		if daily != nil {
			c = b.withSpark(c, dates, gadsSeries(ga.Daily, daily), false, f)
		}
		cards = append(cards, c)
	}
	add(insights.KeyGadsCost, "gads_cost", t.Cost, b.money, gadsCost)
	add(insights.KeyGadsClicks, "gads_clicks", t.Clicks, b.num, gadsClicks)
	add(insights.KeyGadsImpressions, "gads_impressions", t.Impressions, b.num, nil)
	add(insights.KeyGadsCTR, "gads_ctr", t.CTR, pct, nil)
	add(insights.KeyGadsCPC, "gads_avg_cpc", t.AvgCPC, b.money, nil)
	add(insights.KeyGadsConversions, "gads_conversions", t.Conversions, b.num, gadsConversions)
	add(insights.KeyGadsConversionRate, "gads_conversion_rate", t.ConversionRate, pct, nil)
	add(insights.KeyGadsCostPerConv, "gads_cost_per_conversion", t.CostPerConversion, b.money, nil)
	add(insights.KeyGadsConversionValue, "gads_conversion_value", t.ConversionValue, b.money, nil)
	add(insights.KeyGadsROAS, "gads_roas", t.ROAS, roas, nil)
	return cards
}

func (b *builder) googleAds() *section {
	ga := b.r.GoogleAds
	if ga.IsEmpty() {
		return nil
	}
	s := &section{ID: "google_ads"}
	s.Blocks = append(s.Blocks, b.sectionInsights("google_ads")...)
	if cards := b.gadsKPIs(); len(cards) > 0 {
		for i := range cards {
			cards[i].Explain, cards[i].Spark = "", ""
		}
		s.Blocks = append(s.Blocks, block{Kind: "kpis", Span: 12, Tone: "compact", KPIs: cards})
	}

	// Clicks and spend side by side, on the same scale of time.
	dates := gadsDates(ga.Daily)
	clicks := gadsSeries(ga.Daily, gadsClicks)
	wk := wantWeekly(clicks, false)
	s.Blocks = add(s.Blocks, b.trendAuto("gads_clicks", dates, clicks, gadsSeries(ga.PreviousDaily, gadsClicks), b.fmtCompact(), aggSum, false, true, wk), 6, b.hint("gads_clicks"))
	s.Blocks = add(s.Blocks, b.trendAuto("gads_cost", dates, gadsSeries(ga.Daily, gadsCost), gadsSeries(ga.PreviousDaily, gadsCost), b.fmtMoney(), aggSum, false, true, wk), 6, b.hint("gads_cost"))
	s.Blocks = add(s.Blocks, b.gadsSpendBlock(ga.Campaigns), 6, b.hint("gads_spend"))
	s.Blocks = add(s.Blocks, b.gadsResultsBlock(ga.Campaigns), 6, b.hint("gads_conv"))
	s.Blocks = add(s.Blocks, b.gadsShareBlock(ga.Totals), 6, b.hint("gads_share"))
	s.Blocks = add(s.Blocks, b.gadsDevicesBlock(ga.Devices), 6, b.hint("gads_devices"))
	balance(s.Blocks)

	for _, d := range []struct {
		rows                  []model.GadsRow
		title, sub, col, hint string
	}{
		{ga.Campaigns, "table.gads_campaigns", "", "col.gads_campaign", "table_gads"},
		{ga.AdGroups, "table.gads_ad_groups", "", "col.gads_ad_group", ""},
		{ga.Keywords, "table.gads_keywords", "", "col.gads_keyword", "table_gads_keywords"},
		{ga.SearchTerms, "table.gads_search_terms", "table.gads_search_terms.sub", "col.gads_search_term", "table_gads_terms"},
	} {
		if len(d.rows) == 0 {
			continue
		}
		bl := block{Kind: "table", Title: b.t(d.title), Table: b.gadsTable(d.rows, b.t(d.col))}
		if d.sub != "" {
			bl.Sub = b.t(d.sub)
		}
		hint := ""
		if d.hint != "" {
			hint = b.hint(d.hint)
		}
		s.Blocks = add(s.Blocks, bl, 12, hint)
	}
	if len(s.Blocks) == 0 {
		return nil
	}
	return s
}

// gadsSpendBlock splits the spend by campaign type, or by campaign when
// there are not several types.
func (b *builder) gadsSpendBlock(rows []model.GadsRow) block {
	byType := map[string]float64{}
	var types []string
	typed := true
	for _, r := range rows {
		if r.Cost <= 0 {
			continue
		}
		k := strings.TrimSpace(r.Type)
		if k == "" {
			typed = false
			break
		}
		if _, ok := byType[k]; !ok {
			types = append(types, k)
		}
		byType[k] += r.Cost
	}
	type part struct {
		label string
		cost  float64
	}
	var parts []part
	title := b.t("chart.gads_spend_type")
	if typed && len(types) >= 2 {
		for _, k := range types {
			parts = append(parts, part{k, byType[k]})
		}
	} else {
		title = b.t("chart.gads_spend_camp")
		for _, r := range rows {
			if r.Cost > 0 {
				parts = append(parts, part{truncate(r.Key, 40), r.Cost})
			}
		}
	}
	if len(parts) < 2 {
		return block{}
	}
	parts = sortedCopy(parts, func(p part) float64 { return p.cost })
	total := 0.0
	for _, p := range parts {
		total += p.cost
	}
	// Six slices at most: the smallest ones are grouped.
	if len(parts) > 6 {
		rest := part{label: b.t("lbl.others")}
		for _, p := range parts[5:] {
			rest.cost += p.cost
		}
		parts = append(parts[:5:5], rest)
	}
	var slices []charts.Slice
	for i, p := range parts {
		slices = append(slices, charts.Slice{Label: p.label, Value: p.cost, Color: b.seriesColor(i)})
	}
	return block{Kind: "chart", Title: title, mk: func(w, h float64) template.HTML {
		return b.donut(charts.DonutOpts{Slices: slices, CenterValue: i18n.Currency(b.lang, total, b.r.Meta.Currency, 0), CenterLabel: b.t("chart.gads_spend.center"), Format: b.fmtMoney(), Title: title})
	}}
}

// gadsResultsBlock ranks the campaigns by conversions, else by clicks.
func (b *builder) gadsResultsBlock(rows []model.GadsRow) block {
	title := b.t("chart.gads_conv")
	val := func(r model.GadsRow) (float64, *float64) { return r.Conversions, r.PrevConversions }
	if t := model.SumGadsRows(rows); t.Conversions == nil {
		title = b.t("chart.gads_clicks_camp")
		val = func(r model.GadsRow) (float64, *float64) { return r.Clicks, r.PrevClicks }
	}
	top := topN(sortedCopy(rows, func(r model.GadsRow) float64 { v, _ := val(r); return v }), 8)
	var items []charts.BarItem
	for _, r := range top {
		v, p := val(r)
		items = append(items, charts.BarItem{Label: truncate(r.Key, 50), Value: v, Previous: p, Color: b.accent})
	}
	if len(items) < 2 {
		return block{}
	}
	return block{Kind: "chart", Title: title, mk: func(w, h float64) template.HTML {
		return b.bars(charts.BarsOpts{Width: w, Items: items, Format: b.fmtNum(), ShowDelta: true, Title: title})
	}}
}

// gadsShareBlock shows the search impression share and why the rest was
// lost, as a 100 % stacked bar.
func (b *builder) gadsShareBlock(t model.GadsTotals) block {
	won := t.ImpressionShare
	if won == nil || won.Current <= 0 || won.Current > 100 {
		return block{}
	}
	rest := 100 - won.Current
	segs := []charts.StackSegment{{Label: b.t("lbl.gads_share_won"), Value: won.Current, Color: charts.ColorPositive}}
	st := []stat{{Label: b.t("lbl.gads_share_won"), Value: b.pct0(won.Current), Tone: "pos", Delta: b.deltaPts(*won)}}
	for _, x := range []struct {
		m           *model.Metric
		label       string
		color, tone string
	}{
		{t.LostISBudget, "lbl.gads_share_budget", charts.ColorWarning, "warn"},
		{t.LostISRank, "lbl.gads_share_rank", charts.ColorNegative, "neg"},
	} {
		if x.m == nil || x.m.Current <= 0 {
			continue
		}
		segs = append(segs, charts.StackSegment{Label: b.t(x.label), Value: x.m.Current, Color: x.color})
		// Losing fewer impressions is better: no colored delta here, the
		// comparison is given as text.
		s := stat{Label: b.t(x.label), Value: b.pct0(x.m.Current), Tone: x.tone}
		if x.m.Previous != nil {
			s.Sub = b.prevText(x.m.Previous, b.pct0)
		}
		st = append(st, s)
		rest -= x.m.Current
	}
	// Google rounds each share; a larger gap is a loss that was not given.
	if rest >= 2 {
		segs = append(segs, charts.StackSegment{Label: b.t("lbl.gads_share_other"), Value: rest, Color: charts.ColorPrevious})
	}
	title := b.t("chart.gads_share")
	return block{Kind: "chart", Title: title, Sub: b.tf("chart.gads_share.sub", b.pct0(won.Current)), Stats: st, mk: func(w, h float64) template.HTML {
		return b.stacked(charts.StackedOpts{Width: w, Segments: segs, Format: b.fmtShare(), Title: title})
	}}
}

// gadsDeviceLabel translates the device names of Google Ads.
func (b *builder) gadsDeviceLabel(k string) string {
	switch v := strings.ToLower(strings.TrimSpace(k)); {
	case strings.HasPrefix(v, "mobile"), strings.Contains(v, "téléphone"), strings.Contains(v, "phone"):
		return b.t("lbl.mobile")
	case strings.HasPrefix(v, "computer"), strings.HasPrefix(v, "ordinateur"), strings.HasPrefix(v, "desktop"):
		return b.t("lbl.desktop")
	case strings.HasPrefix(v, "tablet"):
		return b.t("lbl.tablet")
	case strings.HasPrefix(v, "tv"), strings.HasPrefix(v, "télé"), strings.Contains(v, "connected tv"):
		return b.t("lbl.gads_tv")
	}
	return k
}

func (b *builder) gadsDevicesBlock(rows []model.GadsRow) block {
	var slices []charts.Slice
	total := 0.0
	for _, r := range sortedCopy(rows, func(r model.GadsRow) float64 { return r.Clicks }) {
		if r.Clicks <= 0 {
			continue
		}
		slices = append(slices, charts.Slice{Label: b.gadsDeviceLabel(r.Key), Value: r.Clicks, Color: b.seriesColor(len(slices))})
		total += r.Clicks
	}
	if len(slices) < 2 {
		return block{}
	}
	title := b.t("chart.gads_devices")
	return block{Kind: "chart", Title: title, mk: func(w, h float64) template.HTML {
		return b.donut(charts.DonutOpts{Slices: slices, CenterValue: i18n.Compact(b.lang, total), CenterLabel: b.t("col.clicks"), Format: b.fmtNum(), Title: title})
	}}
}

// gadsTable renders campaigns, ad groups, keywords or search terms, biggest
// spend first (clicks when the spend is unknown). The rows that spent more
// than an average conversion without bringing any are flagged.
func (b *builder) gadsTable(rows []model.GadsRow, keyLabel string) *table {
	sum := model.SumGadsRows(rows)
	hasCost, hasConv, hasValue := sum.Cost != nil, sum.Conversions != nil, sum.ConversionValue != nil
	hasPrevConv, hasQuality := false, false
	main := func(r model.GadsRow) float64 { return r.Clicks }
	if hasCost {
		main = func(r model.GadsRow) float64 { return r.Cost }
	}
	rows = sortedCopy(rows, main)
	maxMain := 0.0
	for _, r := range rows {
		hasPrevConv = hasPrevConv || r.PrevConversions != nil
		hasQuality = hasQuality || r.QualityScore > 0
		maxMain = math.Max(maxMain, main(r))
	}
	wasted := map[string]bool{}
	if m := b.r.GoogleAds.Totals.CostPerConversion; m != nil {
		w, _ := insights.GadsWaste(rows, m.Current)
		for _, r := range w {
			wasted[gadsRowID(r)] = true
		}
	}

	t := &table{Columns: []column{{Label: "#", Num: true, Width: "rank"}, {Label: keyLabel, Width: "key"}}}
	col := func(show bool, key, width string) {
		if show {
			t.Columns = append(t.Columns, column{Label: b.t(key), Num: true, Width: width})
		}
	}
	col(hasQuality, "col.gads_quality", "")
	col(hasCost, "col.gads_cost", "bar")
	if hasCost {
		col(true, "col.clicks", "")
		col(true, "col.gads_cpc", "")
	} else {
		col(true, "col.clicks", "bar")
		col(true, "col.ctr", "")
	}
	col(hasConv, "col.gads_conv", "")
	col(hasConv && hasPrevConv, "col.delta", "")
	col(hasConv && hasCost, "col.gads_cpa", "")
	if hasValue && hasCost {
		t.Columns = append(t.Columns, column{Label: "ROAS", Num: true})
	}

	none := cell{Text: "–", Num: true, Muted: true}
	ratio := func(num, den float64, f func(float64) string) cell {
		if den <= 0 || num <= 0 {
			return none
		}
		return cell{Text: f(num / den), Num: true}
	}
	for i, r := range rows {
		if i >= b.maxRows {
			break
		}
		cells := []cell{
			{Text: itoa(i + 1), Num: true, Muted: true},
			{Text: truncate(r.Key, 90), Title: r.Key, Sub: strings.Join(nonEmpty(r.Type, r.MatchType, r.Campaign), " · "), Key: true, Wrap: true},
		}
		if hasQuality {
			cells = append(cells, b.gadsQualityCell(r.QualityScore))
		}
		bar := barStyle(main(r), maxMain)
		if hasCost {
			tone := ""
			if wasted[gadsRowID(r)] {
				tone = "neg"
			}
			cells = append(cells,
				cell{Text: b.money(r.Cost), Sub: b.prevText(r.PrevCost, b.money), Num: true, Bar: bar, BarTone: tone},
				cell{Text: b.num(r.Clicks), Sub: b.prevText(r.PrevClicks, b.num), Num: true},
				ratio(r.Cost, r.Clicks, b.money))
		} else {
			cells = append(cells,
				cell{Text: b.num(r.Clicks), Sub: b.prevText(r.PrevClicks, b.num), Num: true, Bar: bar},
				ratio(r.Clicks*100, r.Impressions, func(v float64) string { return i18nPct2(b, v) }))
		}
		if hasConv {
			cells = append(cells, cell{Text: b.num(r.Conversions), Sub: b.prevText(r.PrevConversions, b.num), Num: true, Muted: r.Conversions == 0})
			if hasPrevConv {
				cells = append(cells, cell{Num: true, Delta: b.deltaRel(metricOf(r.Conversions, r.PrevConversions), false, b.num)})
			}
			if hasCost {
				cells = append(cells, ratio(r.Cost, r.Conversions, b.money))
			}
		}
		if hasValue && hasCost {
			cells = append(cells, ratio(r.ConversionValue, r.Cost, func(v float64) string { return b.dec(v, 1) }))
		}
		t.Rows = append(t.Rows, row{Cells: cells})
	}
	return b.limit(t, len(rows))
}

func gadsRowID(r model.GadsRow) string {
	return strings.Join([]string{r.Key, r.Campaign, r.MatchType}, "\x00")
}

func (b *builder) gadsQualityCell(q float64) cell {
	if q <= 0 {
		return cell{Text: "–", Num: true, Muted: true}
	}
	tone := "neg"
	switch {
	case q >= 7:
		tone = "pos"
	case q >= 5:
		tone = "warn"
	}
	return cell{Num: true, Badges: []badge{{Text: b.num(q) + " / 10", Tone: tone}}}
}

// gadsPart1Key returns the Google Ads card shown among the Part 1 key
// indicators: conversions, else clicks; "" without data.
func (b *builder) gadsPart1Key() string {
	switch m, conv := b.r.GoogleAds.Headline(); {
	case m == nil:
		return ""
	case conv:
		return insights.KeyGadsConversions
	}
	return insights.KeyGadsClicks
}

// gadsSkipped reports whether a card is a Google Ads detail left for the
// section: Part 1 keeps the spend, the visits, the results and their price.
func gadsSkipped(key string) bool {
	switch key {
	case insights.KeyGadsCost, insights.KeyGadsClicks, insights.KeyGadsConversions, insights.KeyGadsCostPerConv:
		return false
	}
	return strings.HasPrefix(key, "gads.")
}

// gadsGlossaryKept reports whether a glossary entry is shown: the
// advertising terms only with Google Ads data.
func (b *builder) gadsGlossaryKept(key string) bool {
	return !i18n.GadsGlossaryKeys[key] || !b.r.GoogleAds.IsEmpty()
}

// icoMegaphone is the Google Ads icon.
var icoMegaphone = icon(`<path d="M3 10v4a1 1 0 0 0 1 1h3l9 5V4L7 9H4a1 1 0 0 0-1 1z"/><path d="M7 15v4a1 1 0 0 0 1 1h2l-1-4"/><path d="M19.5 9a4 4 0 0 1 0 6"/>`)
