package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// GadsKind is the kind of Google Ads export table.
type GadsKind string

const (
	GadsCampaigns   GadsKind = "campaigns"    // Campaigns
	GadsAdGroups    GadsKind = "ad_groups"    // Ad groups
	GadsKeywords    GadsKind = "keywords"     // Search keywords
	GadsSearchTerms GadsKind = "search_terms" // Search terms report
	GadsDevices     GadsKind = "devices"      // Devices
	GadsDaily       GadsKind = "daily"        // Any table segmented by day, or the overview chart
)

// GadsResult describes what ParseGadsCSV read.
type GadsResult struct {
	Kind         GadsKind
	Rows         int // rows (or days) kept
	PreviousDays int // days of the comparison period (daily table)
}

type gadsCol int

const (
	acNone gadsCol = iota
	// Dimensions and attributes.
	acDate
	acCampaign
	acType
	acAdGroup
	acKeyword
	acSearchTerm
	acMatchType
	acDevice
	acQuality
	// Metrics (see isMetric).
	acClicks
	acImpressions
	acCost
	acConversions
	acValue
	acImprShare
	acLostBudget
	acLostRank
)

func (c gadsCol) isMetric() bool { return c >= acClicks }

// classifyGadsHeader maps a folded Google Ads header (French or English) to
// its column type. Derived metrics (CTR, CPC, cost per conversion, ROAS...)
// are skipped: the report computes them. Order matters: "Conv. value / cost"
// is neither a value nor a cost, "Search lost IS (budget)" not a budget.
func classifyGadsHeader(h string) gadsCol {
	switch {
	case h == "", isChangeHeader(h), strings.Contains(h, "modif"):
		return acNone
	// Impression share, before impressions.
	case containsAny(h, "lost", "perdu") && !containsAny(h, "top", "haut de page", "abs", "display"):
		switch {
		case strings.Contains(h, "budget"):
			return acLostBudget
		case containsAny(h, "rank", "classement"):
			return acLostRank
		}
		return acNone
	case strings.Contains(h, "impr") && containsAny(h, "share", "taux d'impr", "part d'impr", "part des impr"):
		if containsAny(h, "top", "haut de page", "abs", "exact", "display") {
			return acNone
		}
		return acImprShare
	// Attributes that are never read.
	case containsAny(h, "status", "statut", "etat ", "strateg", "invalid", "non valide", "goal", "objectif", "currency", "devise") || h == "etat",
		strings.HasSuffix(h, " id"), strings.HasPrefix(h, "id "):
		return acNone
	// Derived or secondary metrics.
	case containsAny(h, "ctr", "taux de clic", "taux d'interaction", "interaction", "cpc", "cpm", "cpv", "cpa", "roas", "avg.", "average", "moyen", " moy"),
		containsAny(h, "all conv", "toutes les conv", "view-through", "apres affichage", "cross-device", "multi-appareil", "conv. time", "heure de"),
		containsAny(h, "conv. rate", "conversion rate", "taux de conv"),
		containsAny(h, "conv", "valeur", "value") && containsAny(h, "/", " per ", " par "),
		strings.Contains(h, "conv") && containsAny(h, "action", "source", "category", "categorie"):
		return acNone
	// Dimensions.
	case containsAny(h, "match type", "type de corresp"):
		return acMatchType
	case containsAny(h, "quality score", "niveau de qualite", "niv. de qualite") && !strings.Contains(h, "hist"):
		return acQuality
	case containsAny(h, "search term", "terme de recherche", "termes de recherche"):
		return acSearchTerm
	case containsAny(h, "keyword", "mot cle", "mots cles", "mot-cle", "mots-cles"):
		return acKeyword
	case containsAny(h, "campaign", "campagne") && strings.Contains(h, "type"):
		return acType
	case strings.Contains(h, "type"):
		return acNone
	case containsAny(h, "ad group", "groupe d'annonces"):
		return acAdGroup
	case containsAny(h, "campaign", "campagne"):
		return acCampaign
	case containsAny(h, "device", "appareil"):
		return acDevice
	case h == "day" || h == "jour" || h == "date" || h == "week" || h == "semaine":
		return acDate
	// Metrics.
	case strings.Contains(h, "conv") && containsAny(h, "value", "valeur"):
		return acValue
	case strings.Contains(h, "conv"):
		return acConversions
	case strings.Contains(h, "impr"):
		if containsAny(h, "top", "haut de page", "abs") {
			return acNone
		}
		return acImpressions
	case containsAny(h, "click", "clic"):
		if containsAny(h, "share", "taux", "part ") {
			return acNone
		}
		return acClicks
	case strings.HasPrefix(h, "cost"), strings.HasPrefix(h, "cout"), strings.HasPrefix(h, "spend"), strings.HasPrefix(h, "amount spent"), strings.HasPrefix(h, "depense"):
		return acCost
	}
	return acNone
}

// isGadsPrevious reports whether a folded header holds comparison values.
func isGadsPrevious(h string) bool {
	return isPreviousHeader(h) || containsAny(h, "compare to", "comparer a")
}

type gadsColumns struct {
	first      map[gadsCol]int
	prev       map[gadsCol]int
	prevHeader string
}

func mapGadsColumns(headers []string) gadsColumns {
	c := gadsColumns{first: map[gadsCol]int{}, prev: map[gadsCol]int{}}
	for i, h := range headers {
		col := classifyGadsHeader(h)
		if col == acNone {
			continue
		}
		if col.isMetric() && isGadsPrevious(h) {
			if _, ok := c.prev[col]; !ok {
				c.prev[col] = i
				c.prevHeader = h
			}
			continue
		}
		if _, ok := c.first[col]; !ok {
			c.first[col] = i
		}
	}
	return c
}

func (c gadsColumns) has(col gadsCol) bool { _, ok := c.first[col]; return ok }

func (c gadsColumns) hasPerf() bool {
	return c.has(acClicks) || c.has(acCost) || c.has(acImpressions)
}

// keyCol returns the column holding the row key of a kind.
func (c gadsColumns) keyCol(kind GadsKind) (int, bool) {
	col, ok := map[GadsKind]gadsCol{
		GadsCampaigns: acCampaign, GadsAdGroups: acAdGroup, GadsKeywords: acKeyword,
		GadsSearchTerms: acSearchTerm, GadsDevices: acDevice, GadsDaily: acDate,
	}[kind]
	if !ok {
		return -1, false
	}
	i, ok := c.first[col]
	return i, ok
}

// guessKind returns the most detailed table a header describes, or "".
func (c gadsColumns) guessKind() GadsKind {
	for _, k := range []GadsKind{GadsDaily, GadsSearchTerms, GadsDevices, GadsKeywords, GadsAdGroups, GadsCampaigns} {
		if _, ok := c.keyCol(k); ok {
			return k
		}
	}
	return ""
}

// normalizeGadsKind accepts the GadsKind constants and loose aliases;
// unknown values give "" (guess from the header).
func normalizeGadsKind(k GadsKind) GadsKind {
	switch v := GadsKind(strings.NewReplacer(" ", "_", "-", "_").Replace(fold(string(k)))); v {
	case "", GadsCampaigns, GadsAdGroups, GadsKeywords, GadsSearchTerms, GadsDevices, GadsDaily:
		return v
	}
	return GuessGadsKind(string(k))
}

// GuessGadsKind guesses the table kind from a file name (French or English,
// accents optional). It returns "" when unknown.
func GuessGadsKind(name string) GadsKind {
	h := strings.NewReplacer("_", " ", "-", " ").Replace(fold(name))
	switch {
	case containsAny(h, "search term", "termes de recherche", "terme de recherche"):
		return GadsSearchTerms
	case containsAny(h, "keyword", "mots cles", "mot cle"):
		return GadsKeywords
	case containsAny(h, "ad group", "groupes d'annonces", "groupe d'annonces"):
		return GadsAdGroups
	case containsAny(h, "device", "appareil"):
		return GadsDevices
	case containsAny(h, "daily", "time series", "series chronologiques", "par jour", "jour", "day", "date"):
		return GadsDaily
	case containsAny(h, "campaign", "campagne"):
		return GadsCampaigns
	}
	return ""
}

func gadsLooksFrench(headers []string) bool {
	if looksFrench(headers) {
		return true
	}
	for _, h := range headers {
		if containsAny(h, "cout", "campagne", "valeur", "jour", "mots cles", "groupe d'annonces") {
			return true
		}
	}
	return false
}

// ParseGadsCSV parses one Google Ads CSV download (French or English headers;
// comma, semicolon or tab separated, UTF-8 or UTF-16; the title and date range
// lines above the header are skipped) and merges it into into (created when
// nil). The matching list is replaced; comparison columns fill the previous
// values. Campaign, device and daily tables also update the account totals,
// using the "Total: Account" row when there is one. kind may be empty: it is
// guessed from the header.
func ParseGadsCSV(data []byte, kind GadsKind, into *model.GoogleAds) (*model.GoogleAds, *GadsResult, error) {
	kind = normalizeGadsKind(kind)
	text := decodeText(data)
	// The title lines hold no separator (or a comma inside a date), so the
	// delimiter is the one that gives a readable header.
	for _, blk := range splitBlocks(text) {
		for _, delim := range []rune{'\t', ';', ','} {
			recs, err := readGadsRecords(blk, delim)
			if err != nil {
				continue
			}
			for hdr := 0; hdr < len(recs) && hdr < 10; hdr++ {
				headers := foldAll(recs[hdr])
				cols := mapGadsColumns(headers)
				k := kind
				if k == "" {
					k = cols.guessKind()
				}
				if _, ok := cols.keyCol(k); !ok || !cols.hasPerf() {
					continue
				}
				if into == nil {
					into = &model.GoogleAds{}
				}
				res := applyGads(into, k, cols, recs[hdr+1:], delim == ';' || gadsLooksFrench(headers))
				return into, res, nil
			}
		}
	}
	if kind != "" {
		return into, nil, fmt.Errorf("google ads CSV: no %s table found (French or English headers expected)", kind)
	}
	return into, nil, errors.New("google ads CSV: no known table found: expected a campaign, ad group, keyword, search term, device or day column with clicks, impressions or cost")
}

// readGadsRecords is readRecords, but keeps the empty cells of tab separated
// files (trimming leading spaces would swallow them and shift the columns).
func readGadsRecords(text string, delim rune) ([][]string, error) {
	if delim != '\t' {
		return readRecords(text, delim)
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma, r.LazyQuotes, r.FieldsPerRecord = delim, true, -1
	return r.ReadAll()
}

// gadsTotalLabel returns the label of a total row ("total: account",
// "total : campagnes"), or "" for a data row. The label sits in the first
// filled cell, whatever that column is.
func gadsTotalLabel(rec []string) string {
	for i := range rec {
		v := fold(cell(rec, i))
		if v == "" || v == "--" {
			continue
		}
		// Not isTotalRow: "Total comfort" may be a campaign.
		if v == "total" || v == "totals" || v == "totaux" || strings.HasPrefix(v, "total:") || strings.HasPrefix(v, "total :") {
			return v
		}
		return ""
	}
	return ""
}

func applyGads(ga *model.GoogleAds, kind GadsKind, cols gadsColumns, rows [][]string, decimalComma bool) *GadsResult {
	res := &GadsResult{Kind: kind}
	num := func(rec []string, col gadsCol) float64 {
		i, ok := cols.first[col]
		if !ok {
			return 0
		}
		v, _, _ := parseNumber(cell(rec, i), decimalComma)
		return v
	}
	// A comparison cell holding "--" is a row without activity: zero.
	prev := func(rec []string, col gadsCol) *float64 {
		i, ok := cols.prev[col]
		if !ok {
			return nil
		}
		v, _, _ := parseNumber(cell(rec, i), decimalComma)
		return model.F(v)
	}
	str := func(rec []string, col gadsCol) string {
		if i, ok := cols.first[col]; ok {
			if v := cell(rec, i); v != "--" {
				return v
			}
		}
		return ""
	}
	read := func(rec []string) model.GadsRow {
		return model.GadsRow{
			Clicks: num(rec, acClicks), Impressions: num(rec, acImpressions), Cost: num(rec, acCost),
			Conversions: num(rec, acConversions), ConversionValue: num(rec, acValue),
			PrevClicks: prev(rec, acClicks), PrevImpressions: prev(rec, acImpressions), PrevCost: prev(rec, acCost),
			PrevConversions: prev(rec, acConversions), PrevConversionValue: prev(rec, acValue),
		}
	}

	keyIdx, _ := cols.keyCol(kind)
	dayFirst := kind == GadsDaily && dayFirstDates(rows, keyIdx, decimalComma)
	byKey := map[string]int{}
	var out []model.GadsRow
	var account []string
	for _, rec := range rows {
		if label := gadsTotalLabel(rec); label != "" {
			if containsAny(label, "account", "compte") {
				account = rec
			}
			continue
		}
		key := cell(rec, keyIdx)
		if key == "" || key == "--" {
			continue
		}
		r := read(rec)
		if kind == GadsDaily {
			d, ok := parseGadsDate(key, dayFirst)
			if !ok {
				continue
			}
			key = d
		} else {
			if !gadsActive(r) {
				continue // paused or new entries are exported with zeros
			}
			if kind != GadsCampaigns && kind != GadsDevices {
				r.Campaign = str(rec, acCampaign)
			}
			if kind == GadsCampaigns {
				r.Type = str(rec, acType)
			}
			if kind == GadsKeywords || kind == GadsSearchTerms {
				r.MatchType = str(rec, acMatchType)
			}
			if kind == GadsKeywords {
				r.QualityScore = num(rec, acQuality)
			}
		}
		r.Key = key
		// Tables segmented further (by day, device, network...) hold several
		// rows per entry: they are added up.
		id := strings.Join([]string{key, r.Campaign, r.MatchType}, "\x00")
		if i, ok := byKey[id]; ok {
			addGadsRow(&out[i], r)
			continue
		}
		byKey[id] = len(out)
		out = append(out, r)
	}
	for i := range out {
		roundGadsRow(&out[i])
	}
	res.Rows = len(out)

	if kind == GadsDaily {
		ga.Daily, ga.PreviousDaily = gadsDaily(out, cols.prevHeader)
		res.PreviousDays = len(ga.PreviousDaily)
	} else {
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Cost != out[j].Cost {
				return out[i].Cost > out[j].Cost
			}
			return out[i].Clicks > out[j].Clicks
		})
	}
	switch kind {
	case GadsCampaigns:
		ga.Campaigns = out
	case GadsAdGroups:
		ga.AdGroups = out
	case GadsKeywords:
		ga.Keywords = out
	case GadsSearchTerms:
		ga.SearchTerms = out
	case GadsDevices:
		ga.Devices = out
	}

	// Ad groups, keywords and search terms never cover the whole account
	// (Performance Max, hidden search terms): only their account row counts.
	if kind == GadsCampaigns || kind == GadsDevices || kind == GadsDaily {
		ga.Totals.Update(gadsMeasured(model.SumGadsRows(out), cols, len(out) > 0))
	}
	if account != nil {
		ga.Totals.Update(gadsMeasured(model.SumGadsRows([]model.GadsRow{read(account)}), cols, true))
		for _, x := range []struct {
			col gadsCol
			dst **model.Metric
		}{{acImprShare, &ga.Totals.ImpressionShare}, {acLostBudget, &ga.Totals.LostISBudget}, {acLostRank, &ga.Totals.LostISRank}} {
			if v := num(account, x.col); v > 0 {
				*x.dst = &model.Metric{Current: v}
				if p := prev(account, x.col); p != nil && *p > 0 {
					(*x.dst).Previous = p
				}
			}
		}
	}
	return res
}

// gadsMeasured turns a missing conversion total into zero when the export has
// a conversions column and clicks: conversions are measured, there were none.
func gadsMeasured(t model.GadsTotals, cols gadsColumns, hasRows bool) model.GadsTotals {
	if hasRows && t.Conversions == nil && t.Clicks != nil && cols.has(acConversions) {
		t.Conversions = &model.Metric{}
		if _, ok := cols.prev[acConversions]; ok {
			t.Conversions.Previous = model.F(0)
		}
	}
	return t
}

func gadsActive(r model.GadsRow) bool {
	if r.Clicks > 0 || r.Impressions > 0 || r.Cost > 0 || r.Conversions > 0 {
		return true
	}
	for _, p := range []*float64{r.PrevClicks, r.PrevImpressions, r.PrevCost, r.PrevConversions} {
		if p != nil && *p > 0 {
			return true
		}
	}
	return false
}

func addGadsRow(dst *model.GadsRow, r model.GadsRow) {
	dst.Clicks += r.Clicks
	dst.Impressions += r.Impressions
	dst.Cost += r.Cost
	dst.Conversions += r.Conversions
	dst.ConversionValue += r.ConversionValue
	for _, p := range [][2]*float64{
		{dst.PrevClicks, r.PrevClicks}, {dst.PrevImpressions, r.PrevImpressions}, {dst.PrevCost, r.PrevCost},
		{dst.PrevConversions, r.PrevConversions}, {dst.PrevConversionValue, r.PrevConversionValue},
	} {
		if p[0] != nil && p[1] != nil {
			*p[0] += *p[1]
		}
	}
}

// roundGadsRow removes the floating point noise of summed amounts.
func roundGadsRow(r *model.GadsRow) {
	r.Cost, r.Conversions, r.ConversionValue = round2(r.Cost), round2(r.Conversions), round2(r.ConversionValue)
	for _, p := range []*float64{r.PrevCost, r.PrevConversions, r.PrevConversionValue} {
		if p != nil {
			*p = round2(*p)
		}
	}
}

// gadsDaily splits rows keyed by date into the daily series of both periods.
// Comparison values sit on the rows of the analysed period: their dates are
// shifted to the comparison period.
func gadsDaily(rows []model.GadsRow, prevHeader string) (cur, prev []model.GadsDailyPoint) {
	dates := make([]string, len(rows))
	for i, r := range rows {
		dates[i] = r.Key
	}
	shift := shiftDates(dates, isYearComparison(prevHeader))
	val := func(p *float64) float64 {
		if p == nil {
			return 0
		}
		return *p
	}
	for _, r := range rows {
		cur = append(cur, model.GadsDailyPoint{Date: r.Key, Clicks: r.Clicks, Impressions: r.Impressions, Cost: r.Cost,
			Conversions: r.Conversions, ConversionValue: r.ConversionValue})
		if r.PrevClicks != nil || r.PrevImpressions != nil || r.PrevCost != nil || r.PrevConversions != nil {
			prev = append(prev, model.GadsDailyPoint{Date: shift(r.Key), Clicks: val(r.PrevClicks), Impressions: val(r.PrevImpressions),
				Cost: val(r.PrevCost), Conversions: val(r.PrevConversions), ConversionValue: val(r.PrevConversionValue)})
		}
	}
	for _, pts := range [][]model.GadsDailyPoint{cur, prev} {
		sort.SliceStable(pts, func(i, j int) bool { return pts[i].Date < pts[j].Date })
	}
	return cur, prev
}

// parseGadsDate is parseDate with an optional leading weekday, as in the
// overview charts ("Wed, Jul 1, 2026", "mer. 1 juil. 2026").
func parseGadsDate(s string, dayFirst bool) (string, bool) {
	if d, ok := parseDate(s, dayFirst); ok {
		return d, true
	}
	if _, rest, found := strings.Cut(strings.TrimSpace(s), " "); found {
		return parseDate(rest, dayFirst)
	}
	return "", false
}
