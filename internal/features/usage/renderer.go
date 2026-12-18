package usage

import (
	"fmt"
	"strings"
)

type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(report *UsageReport) {
	fmt.Println("📊 Opencode Usage")
	fmt.Println("═══════════════════════════════════════════════════════════════════════")
	fmt.Println()

	r.renderPeriods(report.Periods)
	fmt.Println()
	r.renderDailyTrend(report.Daily)
}

func (r *Renderer) renderPeriods(periods []PeriodStats) {
	fmt.Println("Period        │ Sessions │ Projects │ Models │  Burned*  │  Cache    │  Total")
	fmt.Println("──────────────┼──────────┼──────────┼────────┼───────────┼───────────┼───────────")

	for _, p := range periods {
		periodName := r.formatPeriodName(p.Period)
		fmt.Printf("%-13s │ %8d │ %8d │ %6d │ %9s │ %9s │ %9s\n",
			periodName,
			p.Sessions,
			p.Projects,
			p.Models,
			r.formatTokens(p.Burned),
			r.formatTokens(p.Cache),
			r.formatTokens(p.Total),
		)
	}

	fmt.Println()
	fmt.Println("* Burned = input + output + reasoning")
	fmt.Println("  Cache   = cache_read + cache_write")
}

func (r *Renderer) renderDailyTrend(daily []DailyStats) {
	if len(daily) == 0 {
		fmt.Println("No data for this month")
		return
	}

	fmt.Println("Daily Trend (This Month)")
	fmt.Println("───────────────────────────────────────────────────────────────────────")

	var maxBurned int64
	for _, d := range daily {
		if d.Burned > maxBurned {
			maxBurned = d.Burned
		}
	}

	for _, d := range daily {
		barLength := 0
		if maxBurned > 0 && d.Burned > 0 {
			barLength = int(float64(d.Burned) / float64(maxBurned) * 20)
		}

		bar := strings.Repeat("▓", barLength) + strings.Repeat("░", 20-barLength)
		fmt.Printf("%s  %s  %s\n", d.Date, bar, r.formatTokens(d.Burned))
	}
}

func (r *Renderer) formatPeriodName(period string) string {
	switch period {
	case "today":
		return "Today"
	case "yesterday":
		return "Yesterday"
	case "week":
		return "This Week"
	case "month":
		return "This Month"
	default:
		return period
	}
}

func (r *Renderer) formatTokens(tokens int64) string {
	if tokens == 0 {
		return "0"
	}

	if tokens >= 1_000_000 {
		return fmt.Sprintf("%.2fM", float64(tokens)/1_000_000)
	}
	if tokens >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(tokens)/1_000)
	}
	return fmt.Sprintf("%d", tokens)
}
