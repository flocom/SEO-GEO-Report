package example

import (
	"math"
	"math/rand/v2"

	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// seedGads gives Google Ads its own random stream, so that the other demo
// data stay unchanged.
const seedGads = 0x47414453 // "GADS"

// googleAds is the Google Ads account of Maison Lumen. Its figures are in
// line with the "google / cpc" traffic of the GA4 demo. Keywords and search
// terms stay in French in both languages, like search queries.
func googleAds(lang string) *model.GoogleAds {
	rng := rand.New(rand.NewPCG(seed1, seedGads))
	series := func(start string, clFrom, clTo, cpc, convRate, basket float64) []model.GadsDailyPoint {
		var out []model.GadsDailyPoint
		for i, d := range days(start, periodDay) {
			t := float64(i) / float64(periodDay-1)
			cl := math.Round(lerp(clFrom, clTo, t) * weekly[d.Weekday()] * (1 + noise(rng, 0.07)))
			conv := math.Round(cl * convRate * (1 + noise(rng, 0.45)))
			out = append(out, model.GadsDailyPoint{
				Date: d.Format("2006-01-02"), Clicks: cl, Impressions: math.Round(cl / 0.031 * (1 + noise(rng, 0.05))),
				Cost: round(cl*cpc*(1+noise(rng, 0.05)), 2), Conversions: conv, ConversionValue: math.Round(conv * basket * (1 + noise(rng, 0.2))),
			})
		}
		return out
	}
	daily := series(curStart, 128, 144, 0.47, 0.0245, 86)
	prevDaily := series(prevStart, 122, 130, 0.46, 0.0196, 83)
	cur, prev := model.SumGadsDaily(daily, nil), model.SumGadsDaily(prevDaily, nil)
	m := func(c, p *model.Metric) *model.Metric {
		return &model.Metric{Current: round(c.Current, 2), Previous: f(round(p.Current, 2))}
	}
	totals := model.GadsTotals{
		Clicks: m(cur.Clicks, prev.Clicks), Impressions: m(cur.Impressions, prev.Impressions), Cost: m(cur.Cost, prev.Cost),
		Conversions: m(cur.Conversions, prev.Conversions), ConversionValue: m(cur.ConversionValue, prev.ConversionValue),
		ImpressionShare: &model.Metric{Current: 58, Previous: f(51)},
		LostISBudget:    &model.Metric{Current: 17, Previous: f(24)},
		LostISRank:      &model.Metric{Current: 25, Previous: f(25)},
	}

	// rows splits the totals between campaigns or devices: shares of clicks,
	// impressions, cost, conversions and value, then the same shares for the
	// comparison period.
	type shares struct{ cur, prev [5][]float64 }
	rows := func(keys, types []string, s shares) []model.GadsRow {
		out := make([]model.GadsRow, len(keys))
		cents := func(v float64, sh []float64) []float64 {
			parts := split(math.Round(v*100), sh)
			for i := range parts {
				parts[i] = round(parts[i]/100, 2)
			}
			return parts
		}
		cl, pcl := split(totals.Clicks.Current, s.cur[0]), split(*totals.Clicks.Previous, s.prev[0])
		im, pim := split(totals.Impressions.Current, s.cur[1]), split(*totals.Impressions.Previous, s.prev[1])
		co, pco := cents(totals.Cost.Current, s.cur[2]), cents(*totals.Cost.Previous, s.prev[2])
		cv, pcv := split(totals.Conversions.Current, s.cur[3]), split(*totals.Conversions.Previous, s.prev[3])
		va, pva := split(totals.ConversionValue.Current, s.cur[4]), split(*totals.ConversionValue.Previous, s.prev[4])
		for i, k := range keys {
			out[i] = model.GadsRow{Key: k, Clicks: cl[i], Impressions: im[i], Cost: co[i], Conversions: cv[i], ConversionValue: va[i],
				PrevClicks: f(pcl[i]), PrevImpressions: f(pim[i]), PrevCost: f(pco[i]), PrevConversions: f(pcv[i]), PrevConversionValue: f(pva[i])}
			if types != nil {
				out[i].Type = types[i]
			}
		}
		return out
	}

	search, shopping, brand, outdoor := tr(lang, "Recherche – Suspensions et lampes", "Search – Pendant lights and lamps"), tr(lang, "Shopping – Meilleures ventes", "Shopping – Best sellers"),
		tr(lang, "Recherche – Marque", "Search – Brand"), tr(lang, "Recherche – Luminaires extérieurs", "Search – Outdoor lighting")
	campaigns := rows(
		[]string{"Performance Max – Catalogue", search, shopping, brand, outdoor, "Remarketing – Display"},
		[]string{"Performance Max", "Search", "Shopping", "Search", "Search", "Display"},
		shares{
			cur: [5][]float64{
				{0.31, 0.24, 0.19, 0.13, 0.05, 0.08}, {0.36, 0.11, 0.20, 0.02, 0.03, 0.28},
				{0.32, 0.30, 0.19, 0.06, 0.07, 0.06}, {0.31, 0.21, 0.24, 0.21, 0.01, 0.02}, {0.32, 0.20, 0.25, 0.20, 0.01, 0.02}},
			prev: [5][]float64{
				{0.24, 0.28, 0.18, 0.14, 0.05, 0.11}, {0.28, 0.13, 0.19, 0.02, 0.03, 0.35},
				{0.25, 0.35, 0.18, 0.06, 0.07, 0.09}, {0.25, 0.26, 0.22, 0.22, 0.02, 0.03}, {0.25, 0.26, 0.23, 0.21, 0.02, 0.03}},
		})
	devices := rows([]string{"mobile", "desktop", "tablet"}, nil, shares{
		cur:  [5][]float64{{0.68, 0.28, 0.04}, {0.71, 0.25, 0.04}, {0.63, 0.33, 0.04}, {0.52, 0.45, 0.03}, {0.47, 0.50, 0.03}},
		prev: [5][]float64{{0.66, 0.29, 0.05}, {0.69, 0.26, 0.05}, {0.62, 0.33, 0.05}, {0.50, 0.46, 0.04}, {0.46, 0.50, 0.04}},
	})

	row := func(key, campaign, match string, quality, clicks, impr, cost, conv, value, pClicks, pCost, pConv float64) model.GadsRow {
		return model.GadsRow{Key: key, Campaign: campaign, MatchType: match, QualityScore: quality, Clicks: clicks, Impressions: impr, Cost: cost,
			Conversions: conv, ConversionValue: value, PrevClicks: f(pClicks), PrevCost: f(pCost), PrevConversions: f(pConv)}
	}
	exact, phrase, broad := tr(lang, "Exact", "Exact match"), tr(lang, "Expression", "Phrase match"), tr(lang, "Large", "Broad match")
	return &model.GoogleAds{
		Totals:        totals,
		Daily:         daily,
		PreviousDaily: prevDaily,
		Campaigns:     campaigns,
		Devices:       devices,
		Keywords: []model.GadsRow{
			row("suspension rotin", search, exact, 9, 742, 8100, 438.6, 21, 2480, 610, 384.3, 14),
			row("lampe de chevet", search, phrase, 7, 618, 11900, 402.1, 14, 1120, 655, 419.2, 13),
			row("lampadaire salon", search, phrase, 6, 431, 9200, 336.4, 9, 2150, 470, 361.9, 9),
			row("luminaire design", search, broad, 4, 389, 14800, 307.5, 4, 510, 402, 309.5, 4),
			row("maison lumen", brand, exact, 10, 1530, 2650, 306, 59, 4720, 1410, 282, 47),
			row("applique extérieure", outdoor, phrase, 5, 402, 7300, 281.4, 2, 170, 371, 252.3, 3),
			row("lampe champignon", search, exact, 8, 366, 4100, 190.3, 11, 980, 140, 77, 4),
		},
		SearchTerms: []model.GadsRow{
			row("suspension rotin", search, "", 0, 548, 5900, 318.2, 17, 2010, 452, 276, 11),
			row("maison lumen", brand, "", 0, 1284, 2100, 256.8, 51, 4080, 1190, 238, 40),
			row("lampe de chevet tactile", search, "", 0, 287, 3600, 180.8, 9, 760, 211, 137.2, 6),
			row("lampadaire arc", search, "", 0, 164, 2700, 129.6, 5, 1420, 158, 123.2, 4),
			row("lampe champignon orange", search, "", 0, 198, 1900, 98.9, 6, 540, 61, 33.6, 2),
			row("luminaire pas cher", search, "", 0, 121, 5400, 94.4, 0, 0, 118, 90.9, 0),
			row("luminaire occasion", search, "", 0, 86, 3900, 67.1, 0, 0, 79, 60, 0),
			row("applique solaire jardin", outdoor, "", 0, 71, 1500, 49.7, 0, 0, 58, 39.4, 0),
		},
	}
}
