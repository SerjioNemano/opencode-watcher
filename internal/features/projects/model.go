package projects

import "fmt"

type ProjectSummary struct {
	ID       string
	Name     string
	Worktree string
	Sessions int
	Models   int
	Burned   int64
	Cache    int64
}

type ProjectPeriodStats struct {
	Period   string
	Sessions int
	Models   int
	Burned   int64
	Cache    int64
	Total    int64
}

type ProjectModelStats struct {
	Model    string
	Provider string
	Sessions int
	Burned   int64
}

type ProjectDetails struct {
	Project *ProjectSummary
	Periods []ProjectPeriodStats
	Models  []ProjectModelStats
}

type ModelInfo struct {
	ID         string `json:"id"`
	ProviderID string `json:"providerID"`
	Variant    string `json:"variant"`
}

func (m ModelInfo) DisplayName() string {
	if m.ProviderID == "" {
		return m.ID
	}
	return fmt.Sprintf("%s/%s", m.ProviderID, m.ID)
}
