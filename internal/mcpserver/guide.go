package mcpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/flocom/SEO-GEO-Report/internal/example"
	"github.com/flocom/SEO-GEO-Report/internal/model"
)

// Instructions are sent to clients at initialization (claude.ai shows them to
// the model). Keep them short: the full guide is a tool / resource.
const Instructions = `SEO & GEO Report formats data YOU provide into a beautiful, bilingual (French/English) HTML + PDF report about a website's visibility in Google (Search Console) and Bing (Bing Webmaster Tools), its traffic (GA4), its products in Google Shopping (Merchant Center, optional), its local visibility (Google Business Profile, optional), its paid ads (Google Ads, optional) and its visibility in AI assistants (GEO: ChatGPT, Perplexity, Gemini, AI Overviews, Copilot...).
It NEVER connects to Google, Bing or any other service: all numbers come from the user (exports, screenshots, copy-paste) and you pass them through the tools.
Start with get_report_guide (workflow, field conventions, what to ask the user), then create_report -> set_search_console / set_bing / set_analytics / set_merchant_center / set_business_profile / set_google_ads / set_geo (or import_*_csv with raw CSV text) -> set_narrative -> validate_report -> render_report, and give the user the returned links. generate_report does everything in one call when you already have all the data.
Every report has two versions on the same page (selector at the top): Essential (key results in plain words, short PDF, opens by default) and Advanced (the full analysis). Always give the user both: view_essential_url and view_advanced_url, pdf_essential_url and pdf_advanced_url, and html_download_url (one file with both versions).
Data with a native section goes to its tool, never to a free-text section (add_text_section): Google Business Profile -> set_business_profile, Bing Webmaster Tools -> set_bing, Google Merchant Center -> set_merchant_center, Google Ads -> set_google_ads.
Conventions: percentages in percent (3.2 = 3.2 %), dates YYYY-MM-DD, durations in seconds, every metric = {"current": x, "previous": y} where previous is the comparison period (drives the progress visuals).`

// GuideMarkdown returns the full workflow guide, in English, for the model.
func GuideMarkdown(includeExample bool, lang string) string {
	var b strings.Builder
	b.WriteString(guideText)
	b.WriteString("\n## Section ids\n\nBuilt-in sections, in display order: `")
	b.WriteString(strings.Join(model.SectionIDs, "`, `"))
	b.WriteString("`.\nUse them in `narrative.section_notes` keys, `sections[].after` and `options.hide_sections`.\n")
	if includeExample {
		ex, err := CompactExample(lang)
		if err == nil {
			fmt.Fprintf(&b, "\n## Compact example (%s)\n\nArrays are truncated to 3 items; the full example is the resource `seogeo://example/%s`.\n\n```json\n%s\n```\n", normLang(lang), normLang(lang), ex)
		}
	}
	return b.String()
}

const guideText = `# SEO & GEO Report — guide for the assistant

This server turns data that the USER supplies into a polished, very visual report
(KPI cards with progress arrows, charts, tables, automatic insights, glossary for
beginners), in French or English, as an HTML page hosted by the server (shareable
link) and as a PDF. **It never fetches data itself** and has no access to Google:
you collect the numbers from the user and pass them in.

## Workflow

1. **Ask the user** (keep it short, one message):
   - site name and URL, report language (fr/en), period analysed and comparison
     period (previous period or same period last year), client / agency names (optional);
   - the exports they can share (see "What to ask for" below). Pasted tables,
     CSV files, screenshots and PDF exports all work: you read them and extract the numbers.
2. ` + "`create_report`" + ` with the meta → you get a ` + "`report_id`" + `.
3. Fill the data, section by section (each call can be repeated; ` + "`mode: \"merge\"`" + ` (default) only
   replaces the keys you send, ` + "`mode: \"replace\"`" + ` replaces the whole section):
   - ` + "`set_search_console`" + ` (or ` + "`import_search_console_csv`" + ` with the raw text of a GSC CSV export: Queries, Pages, Countries, Devices, Dates, Search appearance),
   - ` + "`set_bing`" + ` (or ` + "`import_bing_csv`" + ` with the raw text of a Bing Webmaster Tools CSV export: Search Performance keywords / pages / daily chart, AI Performance grounding queries / pages / daily chart),
   - ` + "`set_analytics`" + ` (or ` + "`import_analytics_csv`" + ` with a GA4 "Download CSV" export: channels, source/medium, landing pages, daily),
   - ` + "`set_merchant_center`" + ` (or ` + "`import_merchant_center_csv`" + ` with the raw text of a Google Merchant Center CSV export: performance by product / day / marketing method / category / country, products with their status, issues, price competitiveness) when the site sells products,
   - ` + "`set_business_profile`" + ` (or ` + "`import_business_profile_csv`" + ` with the raw text of a Google Business Profile CSV export: Performance / bulk insights per location, daily metrics, search keywords, reviews) when the business has a local Google profile (ex Google My Business),
   - ` + "`set_google_ads`" + ` (or ` + "`import_google_ads_csv`" + ` with the raw text of a Google Ads CSV download: campaigns, ad groups, keywords, search terms, devices, or any of them segmented by day) when the site advertises on Google,
   - ` + "`set_geo`" + ` for AI visibility (AI referrals, citation checks, share of voice, AI Overviews, AI crawlers).
4. ` + "`set_narrative`" + `: write the executive summary, highlights, concerns, actions done and
   recommendations **based on the numbers** (be specific, cite figures, plain language for
   non-experts). Add free Markdown sections with ` + "`add_text_section`" + ` if useful, but **never for
   data that has a native section**: Google Business Profile figures go to ` + "`set_business_profile`" + `,
   Bing Webmaster Tools figures to ` + "`set_bing`" + `, Merchant Center figures to ` + "`set_merchant_center`" + `,
   Google Ads figures to ` + "`set_google_ads`" + `
   (the native sections draw charts, compute progress and insights; a text section does not).
5. ` + "`validate_report`" + ` → fix errors, consider warnings (missing previous values, ratios instead of percents...).
6. ` + "`render_report`" + ` → returns the public links of the report, plus a summary of KPIs and
   automatic insights. Give the links to the user and comment the key takeaways.
   Rendering again after a change updates the same URLs.
   **Two versions, one page**: every report holds an **Essential** version (cover and key
   results in plain words: verdict, channel scorecard, wins, key indicators, AI visibility,
   what was done / what is next, a short glossary; a PDF of a few pages) and an **Advanced**
   version (the full report with the detailed analysis, tables and glossary). Readers switch
   with the selector at the top of the page. The links: ` + "`view_essential_url`" + `,
   ` + "`view_advanced_url`" + `, ` + "`pdf_essential_url`" + ` (short), ` + "`pdf_advanced_url`" + ` (full),
   ` + "`html_download_url`" + ` (one interactive file with both versions); ` + "`html_url`" + ` / ` + "`pdf_url`" + `
   open on the default version. Give the user both versions: Essential for the business
   owner, Advanced for the team or the agency. ` + "`view`" + ` (render_report / generate_report)
   picks the version html_url, pdf_url and a PDF generated now open on;
   ` + "`options.default_view`" + ` (essential by default, or advanced) sets the report's default.
7. Next month: ` + "`duplicate_report`" + ` (keeps meta, branding, pending actions and recommendations; clears data) then fill the new data.

One-shot alternative: ` + "`generate_report`" + ` with the complete report JSON (same structure as
the resource ` + "`seogeo://schema`" + `) renders immediately.

## Conventions (important)

- **Percentages are in percent**: CTR 3.2 means 3.2 %, engagement rate 62.5 means 62.5 %.
  Never send ratios like 0.032. Share of voice and citation rates too.
- **Dates**: ` + "`YYYY-MM-DD`" + `. Daily arrays are chronological.
- **Durations**: seconds (GA4 "1m 32s" → 92).
- **Metric** objects: ` + "`{\"current\": 1234, \"previous\": 1100}`" + `. ` + "`previous`" + ` is the value for the comparison
  period; omit it when unknown (no progress shown). Rows use ` + "`prev_clicks`" + `, ` + "`prev_sessions`" + `,
  ` + "`prev_position`" + `... for the same purpose.
- **Average position**: lower is better; the report handles the inverted logic.
- **CTR** is computed from clicks/impressions when omitted; **position distribution** is computed from
  queries when omitted; **AI referrals** are detected automatically from ` + "`analytics.sources`" + `
  (chatgpt.com, perplexity.ai, gemini.google.com, copilot.microsoft.com, claude.ai...) when ` + "`geo.ai_referrals`" + ` is empty.
- Numbers must be plain JSON numbers (no thousands separators, no "%" signs).
- Free text fields accept Markdown. Write narrative texts in the report language.
- Only send what you know. Every section is optional; the report adapts and hides empty parts.
  Never invent numbers: if something is missing, ask the user or leave it out.

## What to ask the user for

**Google Search Console** (Performance > Search results; set the date range and "Compare";
then "Export" > CSV/Excel/Google Sheets — the zip contains Queries, Pages, Countries, Devices,
Search appearance, Dates):
- totals: clicks, impressions, average CTR, average position (current + previous),
- daily chart (Dates table) for the period and the comparison period,
- top queries and top pages (with comparison columns if possible),
- countries and devices,
- optional: Indexing > Pages (indexed / not indexed + reasons), Core Web Vitals (good / needs
  improvement / poor URLs, mobile and desktop), sitemaps, branded vs non-branded split
  (give the brand terms; you can compute it from the queries).

**Bing Webmaster Tools** (optional, if the site is verified there; Bing also powers DuckDuckGo,
Ecosia, Yahoo and Microsoft Copilot):
- Search Performance (set the date range and enable the comparison, then export): totals (clicks,
  impressions, average CTR, average position, current + previous), the daily chart, keywords and pages,
- AI Performance (citations of the site in Copilot and Bing AI answers): total citations and average
  cited pages (current + previous), the daily chart, grounding queries (citations, citation share,
  intent, topic) and cited pages. Total citations are computed from the daily chart or the pages
  when omitted.
Put these numbers in ` + "`bing`" + ` (set_bing or import_bing_csv), not in a free-text section.

**Google Merchant Center** (optional, only for sites that sell products: it adds a "Google Shopping"
section and a Shopping clicks card in the key indicators). In Merchant Center (Merchant Center Next),
set the date range and the comparison, then download each table as CSV:
- Performance (Analytics / "Performance" page): totals (clicks, impressions, CTR, conversions and
  conversion value if tracked, current + previous), the daily chart, the tables by product (title,
  item / offer ID), by marketing method / program (free listings vs Shopping ads, Images, YouTube),
  by category, brand and country,
- Products > All products (download: one row per product with its status) or the overview counts:
  approved, limited, not approved (disapproved), pending,
- Products > Needs attention / Diagnostics: issues with the number of products affected, severity
  (critical = disapproved, warning = limited, info = suggestion) and the programs affected,
- Price competitiveness (Analytics / Growth > Price competitiveness): your price vs the benchmark price
  per product.
Totals are computed from the daily chart, else from the program table, when omitted.
Put these numbers in ` + "`merchant_center`" + ` (set_merchant_center), not in a free-text section.

**Google Business Profile** (optional, for businesses with a local Google profile, ex Google My
Business: it adds a "Google Business Profile" section and a profile actions card in the key
indicators). In the profile (business.google.com or "Edit profile" in Google Search), open
**Performance**, set the period (and compare with the previous period when available), then note
or download:
- views ("people who viewed your Business Profile") split by platform and device: Google Search
  mobile, Google Search desktop, Google Maps mobile, Google Maps desktop,
- interactions and each action: calls, chat messages, bookings, directions, website clicks (and
  food orders / menu clicks for restaurants), current + previous,
- the daily chart if available, and "Searches breakdown": the search terms used to find the
  business with their number of searches (GBP shows "<15" for small values: send 15 with
  below_threshold true),
- reviews: average rating and number of reviews (now and at the start of the period), new reviews,
  the star distribution, the reply rate and a few recent reviews (text as written, date, replied or not),
- the profile checklist (hours, special hours, categories, description, photos, products, services,
  website, phone, attributes...) and posts / photos published.
Several locations: the bulk "Insights" export (one row per store code) or Business Profile Manager
gives one row per location → ` + "`locations`" + ` (totals are summed). All of it goes to
` + "`business_profile`" + ` (set_business_profile or import_business_profile_csv), never to a free-text section.

**Google Ads** (optional, only for sites that advertise on Google: it adds a "Google Ads" section and
an ad results card in the key indicators). In Google Ads, set the date range and the comparison, then
download each table as CSV (download icon above the table):
- Campaigns: campaign, campaign type, clicks, impressions, cost, conversions, conversion value
  (current + previous); add the columns "Search impr. share", "Search lost IS (budget)" and
  "Search lost IS (rank)" if possible,
- Insights and reports > Search terms: what people really typed, with clicks, cost and conversions,
- Search keywords (match type, quality score), Ad groups, Devices,
- the daily figures: the campaigns table with Segment > Time > Day, or the overview chart.
Amounts are in ` + "`meta.currency`" + ` (never in micros). ` + "`roas`" + ` is a ratio: "Conv. value / cost" 4.2 means
4.2, not 420. Totals are summed from the daily series, else the campaigns; CTR, cost per click,
conversion rate, cost per conversion and ROAS are computed. Send ` + "`conversions: {current: 0}`" + ` when they are
tracked but there were none, and leave conversions out when they are not tracked. Shopping ads may also
appear in Merchant Center: do not add the two up.
Put these numbers in ` + "`google_ads`" + ` (set_google_ads or import_google_ads_csv), not in a free-text section.

**Google Analytics 4** (Reports > Acquisition > Traffic acquisition, Engagement > Landing page;
with a comparison date range; "Share this report" > "Download file" > CSV):
- totals: sessions, active users, new users, engaged sessions, engagement rate, average engagement
  time, views, key events, revenue (all channels, and organic search only if possible),
- sessions by default channel group, by session source / medium (this is where AI assistants
  appear: chatgpt.com / referral, perplexity.ai...), top landing pages, daily sessions.

**GEO (visibility in AI assistants)** — manual checks the user (or you, if you have web
access) performed:
- prompts asked to ChatGPT, Perplexity, Gemini, Copilot, Google AI Overviews / AI Mode, Claude:
  is the site cited (linked)? mentioned? position among sources? competitors cited? (and the
  result of the same check last time → ` + "`previously_cited`" + `),
- share of voice: % of answers mentioning each brand (self + competitors),
- queries with an AI Overview and whether the site is cited,
- AI crawler hits from server logs (GPTBot, OAI-SearchBot, ClaudeBot, PerplexityBot,
  Google-Extended...) if available.

## Narrative tips

- Executive summary: 3-6 sentences, start with the overall trend, quantify (e.g. "+18 % clicks vs
  last quarter"), mention the main driver and the main risk.
- Highlights / concerns: one sentence each, with a figure.
- Actions: what was done during the period (status done / in_progress / planned, category seo,
  geo, technical, content, netlinking, ads, ux, tracking).
- Recommendations: concrete next steps with priority (high/medium/low) and effort.
- ` + "`section_notes`" + `: short Markdown commentary displayed inside a built-in section (keys = section ids).
- Custom sections (` + "`add_text_section`" + `): methodology, glossary additions, competitor analysis...
  placed with ` + "`after`" + ` = a section id, ` + "`start`" + ` or ` + "`end`" + `; style plain, info, success, warning or note.

## Options

` + "`set_options`" + `: ` + "`hide_sections`" + ` (section ids), ` + "`max_table_rows`" + ` (default 15), ` + "`show_glossary`" + `,
` + "`beginner_hints`" + ` ("how to read this chart" explanations), ` + "`auto_insights`" + ` (automatic observations),
` + "`default_view`" + ` (` + "`essential`" + `, the default, or ` + "`advanced`" + `: the version of the report shown first;
hosted pages also accept ` + "`?view=essential|advanced`" + `, combined with ` + "`?lang=`" + `).
Branding: ` + "`meta.brand_color`" + ` (hex), ` + "`meta.logo_url`" + ` (https URL or data: URI), ` + "`meta.prepared_by`" + `, ` + "`meta.prepared_for`" + `.
`

// CompactExample returns the demo report as indented JSON with every array
// truncated to 3 items.
func CompactExample(lang string) (string, error) {
	b, err := example.DemoJSON(normLang(lang))
	if err != nil {
		return "", err
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return "", err
	}
	v = truncateArrays(v, 3)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSpace(buf.String()), nil
}

func truncateArrays(v any, n int) any {
	switch t := v.(type) {
	case []any:
		if len(t) > n {
			t = t[:n]
		}
		for i := range t {
			t[i] = truncateArrays(t[i], n)
		}
		return t
	case map[string]any:
		for k := range t {
			t[k] = truncateArrays(t[k], n)
		}
		return t
	default:
		return v
	}
}

// ExampleJSON returns the full demo report as indented JSON.
func ExampleJSON(lang string) ([]byte, error) {
	return example.DemoJSON(normLang(lang))
}

// SchemaJSON returns the JSON schema of model.Report.
func SchemaJSON() ([]byte, error) {
	s, err := jsonschema.For[model.Report](nil)
	if err != nil {
		return nil, err
	}
	s.Schema = "https://json-schema.org/draft/2020-12/schema"
	s.Title = "SEO & GEO report input"
	s.Description = "Input data of a SEO/GEO visibility report. Percentages are in percent (3.2 = 3.2 %), dates YYYY-MM-DD, durations in seconds."
	return json.MarshalIndent(s, "", "  ")
}

func normLang(l string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(l)), "en") {
		return "en"
	}
	return "fr"
}
