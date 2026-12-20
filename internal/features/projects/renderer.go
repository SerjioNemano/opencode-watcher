package projects

import (
	"fmt"
	"strings"
)

type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) RenderProjectsList(projects []ProjectSummary) {
	fmt.Println("📁 Top Projects (All Time)")
	fmt.Println("═══════════════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Printf("%-3s │ %-40s │ %8s │ %6s │ %9s │ %9s\n",
		"#", "Project", "Sessions", "Models", "Burned", "Cache")
	fmt.Println("────┼──────────────────────────────────────────┼──────────┼────────┼───────────┼───────────")

	for i, p := range projects {
		name := r.formatProjectName(&p)
		fmt.Printf("%-3d │ %-40s │ %8d │ %6d │ %9s │ %9s\n",
			i+1,
			name,
			p.Sessions,
			p.Models,
			r.formatTokens(p.Burned),
			r.formatTokens(p.Cache),
		)
	}
	fmt.Println()
}

func (r *Renderer) RenderProjectDetails(details *ProjectDetails) {
	name := r.formatProjectName(details.Project)

	fmt.Printf("📁 Project: %s\n", name)
	fmt.Println("═══════════════════════════════════════════════════════════════════════")
	fmt.Println()

	fmt.Printf("Total: %d sessions │ %d models │ %s burned │ %s cache\n\n",
		details.Project.Sessions,
		details.Project.Models,
		r.formatTokens(details.Project.Burned),
		r.formatTokens(details.Project.Cache),
	)

	fmt.Println("Period        │ Sessions │ Models │  Burned   │  Cache    │  Total")
	fmt.Println("──────────────┼──────────┼────────┼───────────┼───────────┼───────────")

	for _, p := range details.Periods {
		fmt.Printf("%-13s │ %8d │ %6d │ %9s │ %9s │ %9s\n",
			r.formatPeriodName(p.Period),
			p.Sessions,
			p.Models,
			r.formatTokens(p.Burned),
			r.formatTokens(p.Cache),
			r.formatTokens(p.Total),
		)
	}

	if len(details.Models) > 0 {
		fmt.Println()
		fmt.Println("🤖 Models used in this project:")
		fmt.Println(strings.Repeat("─", 70))

		var totalBurned int64
		for _, m := range details.Models {
			totalBurned += m.Burned
		}

		for _, m := range details.Models {
			percent := 0.0
			if totalBurned > 0 {
				percent = float64(m.Burned) / float64(totalBurned) * 100
			}
			modelName := ModelInfo{
				ID:         m.Model,
				ProviderID: m.Provider,
			}.DisplayName()
			fmt.Printf("  • %-30s %5d sessions │ %9s │ %5.1f%%\n",
				modelName,
				m.Sessions,
				r.formatTokens(m.Burned),
				percent,
			)
		}
	}
	fmt.Println()
}

func (r *Renderer) formatProjectName(p *ProjectSummary) string {
	name := p.Worktree
	if p.Name != "" {
		name = p.Name
	}
	if len(name) > 40 {
		name = "..." + name[len(name)-37:]
	}
	return name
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

func (r *Renderer) FormatTokens(tokens int64) string {
	return r.formatTokens(tokens)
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
