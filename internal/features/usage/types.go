package usage

type PeriodStats struct {
	Period   string
	Sessions int
	Models   int
	Projects int
	Burned   int64
	Cache    int64
	Total    int64
}

type DailyStats struct {
	Date     string // "2026-12-18"
	Sessions int
	Burned   int64
	Cache    int64
}

type UsageReport struct {
	Periods []PeriodStats
	Daily   []DailyStats
}
