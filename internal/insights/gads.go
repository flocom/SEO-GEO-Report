package insights

import (
	"math"
	"strings"

	"github.com/flocom/SEO-GEO-Report/internal/i18n"
	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// KPI keys of Google Ads.
const (
	KeyGadsCost            = "gads.cost"
	KeyGadsClicks          = "gads.clicks"
	KeyGadsImpressions     = "gads.impressions"
	KeyGadsCTR             = "gads.ctr"
	KeyGadsCPC             = "gads.avg_cpc"
	KeyGadsConversions     = "gads.conversions"
	KeyGadsConversionRate  = "gads.conversion_rate"
	KeyGadsCostPerConv     = "gads.cost_per_conversion"
	KeyGadsConversionValue = "gads.conversion_value"
	KeyGadsROAS            = "gads.roas"
)

// gadsLostBudgetAlert is the impression share lost because of the budget
// (percent) from which the report mentions it.
const gadsLostBudgetAlert = 10.0

func gadsKPIs(a *Analysis, ga *model.GoogleAds) {
	t := ga.Totals
	for _, k := range []struct {
		key string
		m   *model.Metric
	}{
		{KeyGadsClicks, t.Clicks}, {KeyGadsImpressions, t.Impressions}, {KeyGadsCTR, t.CTR}, {KeyGadsConversions, t.Conversions},
		{KeyGadsConversionRate, t.ConversionRate}, {KeyGadsConversionValue, t.ConversionValue}, {KeyGadsROAS, t.ROAS},
	} {
		if k.m != nil {
			a.KPIs[k.key] = kpiStatus(k.key, *k.m, false)
		}
	}
	// Paying less per click or per conversion is better.
	for _, k := range []struct {
		key string
		m   *model.Metric
	}{{KeyGadsCPC, t.AvgCPC}, {KeyGadsCostPerConv, t.CostPerConversion}} {
		if k.m != nil {
			st := kpiStatus(k.key, *k.m, false)
			st.Tone = opposite(st.Tone)
			a.KPIs[k.key] = st
		}
	}
	// Spending more or less is a decision, neither good nor bad news.
	if t.Cost != nil {
		st := kpiStatus(KeyGadsCost, *t.Cost, false)
		st.Tone = Neutral
		a.KPIs[KeyGadsCost] = st
	}
}

func opposite(t Tone) Tone {
	switch t {
	case Positive:
		return Negative
	case Negative:
		return Positive
	}
	return t
}

// GadsWaste returns the rows that spent at least the average cost of a
// conversion without bringing any, and what they cost together. Nothing is
// returned when conversions are unknown for these rows.
func GadsWaste(rows []model.GadsRow, costPerConversion float64) (wasted []model.GadsRow, cost float64) {
	if costPerConversion <= 0 {
		return nil, 0
	}
	measured := false
	for _, r := range rows {
		measured = measured || r.Conversions > 0
		if r.Conversions == 0 && r.Cost >= costPerConversion && strings.TrimSpace(r.Key) != "" {
			wasted = append(wasted, r)
			cost += r.Cost
		}
	}
	if !measured {
		return nil, 0
	}
	return wasted, cost
}

// amount formats an amount like the KPI cards: cents below 1,000.
func (w *writer) amount(v float64) string { return i18n.Currency(w.lang, v, w.currency, -1) }

func gadsInsights(w *writer, ga *model.GoogleAds) {
	const sec = "google_ads"
	t := ga.Totals
	hasConv := t.Conversions != nil && t.Conversions.Current > 0

	// What the ads brought, for what price.
	if main, isConv := ga.Headline(); main != nil {
		what := w.plural2(main.Current, "clic", "clics", "click", "clicks")
		if isConv {
			what = w.plural2(main.Current, "conversion", "conversions", "conversion", "conversions")
		}
		spent := ""
		if t.Cost != nil && t.Cost.Current > 0 {
			spent = " " + w.pick("pour", "for") + " " + w.amount(t.Cost.Current) + " " + w.pick("dépensés", "spent")
		}
		if pct, ok := main.DeltaPct(); ok && toneOf(*main, false) != Neutral {
			tone := toneOf(*main, false)
			fr, en := "Vos annonces Google Ads rapportent plus : %s (%s)%s.", "Your Google Ads bring more: %s (%s)%s."
			if tone == Negative {
				fr, en = "Vos annonces Google Ads rapportent moins : %s (%s)%s.", "Your Google Ads bring less: %s (%s)%s."
			}
			w.add(tone, sec, 50+bump(pct)/2, fr, en, what, w.spc(pct, main.Current, *main.Previous), spent)
		} else {
			w.add(Neutral, sec, 36, "Vos annonces Google Ads ont rapporté %s%s.", "Your Google Ads brought %s%s.", what, spent)
		}
	}

	// Conversions tracked but none recorded, or worse than before.
	if t.Conversions != nil && t.Conversions.Current == 0 && t.Clicks != nil && t.Clicks.Current >= 30 {
		w.add(Negative, sec, 52,
			"Aucune conversion enregistrée dans Google Ads malgré %s clics : vérifiez le suivi des conversions, puis les pages d'arrivée des annonces.",
			"No conversion recorded in Google Ads despite %s clicks: check conversion tracking, then the landing pages of the ads.",
			w.n(t.Clicks.Current))
	}

	// Cost per conversion.
	if m := t.CostPerConversion; m != nil && hasConv {
		if pct, ok := m.DeltaPct(); ok && toneOf(*m, false) != Neutral {
			if pct < 0 {
				w.add(Positive, sec, 44+bump(pct)/2,
					"Chaque conversion Google Ads coûte moins cher : %s contre %s sur la période de comparaison.",
					"Each Google Ads conversion costs less: %s vs %s in the comparison period.",
					w.amount(m.Current), w.amount(*m.Previous))
			} else {
				w.add(Negative, sec, 46+bump(pct)/2,
					"Chaque conversion Google Ads coûte plus cher : %s contre %s sur la période de comparaison.",
					"Each Google Ads conversion costs more: %s vs %s in the comparison period.",
					w.amount(m.Current), w.amount(*m.Previous))
			}
		}
	}

	// Return on ad spend.
	if m := t.ROAS; m != nil && m.Current > 0 {
		one := i18n.Currency(w.lang, 1, w.currency, 0)
		if m.Current < 1 {
			w.add(Negative, sec, 48,
				"Les annonces Google Ads rapportent moins qu'elles ne coûtent : %s de ventes pour %s dépensé.",
				"Google Ads earn less than they cost: %s of sales per %s spent.",
				i18n.Currency(w.lang, m.Current, w.currency, 2), one)
		} else {
			tone := Neutral
			if m.HasPrevious() {
				tone = toneOf(*m, false)
			}
			w.add(tone, sec, 40,
				"Pour %s dépensé dans Google Ads, les annonces rapportent %s de ventes.",
				"For every %s spent on Google Ads, the ads bring in %s of sales.",
				one, i18n.Currency(w.lang, m.Current, w.currency, 2))
		}
	}

	// Money spent without result: search terms first (they can be excluded),
	// else keywords, else campaigns.
	if m := t.CostPerConversion; m != nil && hasConv {
		for _, src := range []struct {
			rows               []model.GadsRow
			fr1, frN           string
			en1, enN           string
			adviceFR, adviceEN string
		}{
			{ga.SearchTerms, "recherche", "recherches", "search term", "search terms", "à exclure si cela ne correspond pas à votre offre", "exclude whatever does not match what you sell"},
			{ga.Keywords, "mot-clé", "mots-clés", "keyword", "keywords", "à revoir ou à mettre en pause", "to review or pause"},
			{ga.Campaigns, "campagne", "campagnes", "campaign", "campaigns", "à revoir en priorité", "to review first"},
		} {
			rows, cost := GadsWaste(src.rows, m.Current)
			if len(rows) == 0 {
				continue
			}
			top := rows[0]
			for _, r := range rows {
				if r.Cost > top.Cost {
					top = r
				}
			}
			name := w.q(top.Key)
			if len(rows) > 1 {
				name = w.pick("surtout ", "mostly ") + name
			}
			w.add(Negative, sec, 43,
				"Dépense sans résultat dans Google Ads : %s sur %s sans aucune conversion (%s), %s.",
				"Google Ads spend without results: %s on %s with no conversion (%s), %s.",
				w.amount(cost), w.plural2(float64(len(rows)), src.fr1, src.frN, src.en1, src.enN), name, w.pick(src.adviceFR, src.adviceEN))
			break
		}
	}

	// Impressions missed because of the budget.
	if m := t.LostISBudget; m != nil && m.Current >= gadsLostBudgetAlert {
		w.add(Neutral, sec, 34+math.Min(m.Current, 50)/10,
			"Vos annonces ont manqué %s des affichages possibles sur Google faute de budget.",
			"Your ads missed %s of the possible impressions on Google because of the budget.",
			w.p(m.Current))
	}
}
