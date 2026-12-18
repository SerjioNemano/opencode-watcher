package usage

import (
	"database/sql"
	"fmt"
	"time"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{db: db}
}

func (s *Storage) GetUsageReport() (*UsageReport, error) {
	periods, err := s.getPeriodStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get period stats: %w", err)
	}

	daily, err := s.getDailyStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get daily stats: %w", err)
	}

	return &UsageReport{
		Periods: periods,
		Daily:   daily,
	}, nil
}

func (s *Storage) getPeriodStats() ([]PeriodStats, error) {
	now := time.Now()

	today, err := s.getStatsForPeriod("today", s.getStartOfDay(now), now)
	if err != nil {
		return nil, err
	}

	yesterday, err := s.getStatsForPeriod(
		"yesterday",
		s.getStartOfDay(now.AddDate(0, 0, -1)),
		s.getStartOfDay(now),
	)
	if err != nil {
		return nil, err
	}

	week, err := s.getStatsForPeriod("week", s.getStartOfWeek(now), now)
	if err != nil {
		return nil, err
	}

	month, err := s.getStatsForPeriod("month", s.getStartOfMonth(now), now)
	if err != nil {
		return nil, err
	}

	return []PeriodStats{today, yesterday, week, month}, nil
}

func (s *Storage) getStatsForPeriod(period string, start, end time.Time) (PeriodStats, error) {
	startMs := start.UnixMilli()
	endMs := end.UnixMilli()

	query := `
		select 
			count(id) as sessions,
			count(distinct model) as models,
			count(distinct project_id) as projects,
			coalesce(sum(tokens_input + tokens_output + tokens_reasoning), 0) as burned,
			coalesce(sum(tokens_cache_read + tokens_cache_write), 0) as cache,
			coalesce(
				sum(
					tokens_input
					+ tokens_output
					+ tokens_reasoning
					+ tokens_cache_read
					+ tokens_cache_write
				), 0) as total
		from
			session_v2
		where
			time_created >= ?
		and
			time_created < ?
		and
			parent_id is null
	`

	var p PeriodStats
	p.Period = period

	err := s.db.QueryRow(query, startMs, endMs).Scan(
		&p.Sessions,
		&p.Models,
		&p.Projects,
		&p.Burned,
		&p.Cache,
		&p.Total,
	)
	if err != nil {
		return p, fmt.Errorf("query stats for %s: %w", period, err)
	}

	return p, nil
}

func (s *Storage) getStartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func (s *Storage) getStartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	start := t.AddDate(0, 0, -weekday+1)
	return s.getStartOfDay(start)
}

func (s *Storage) getStartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func (s *Storage) getDailyStats() ([]DailyStats, error) {
	now := time.Now()
	startOfMonth := s.getStartOfMonth(now)
	startMs := startOfMonth.UnixMilli()

	query := `
		select 
			date(time_created / 1000, 'unixepoch', 'localtime') as date,
			count(id) as sessions,
			coalesce(sum(tokens_input + tokens_output + tokens_reasoning), 0) as burned,
			coalesce(sum(tokens_cache_read + tokens_cache_write), 0) as cache
		from
			session_v2
		where
			time_created >= ?
		and
			parent_id  is null
		group by
			date
		order by
			date
	`

	rows, err := s.db.Query(query, startMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dailyMap := make(map[string]DailyStats)
	for rows.Next() {
		var d DailyStats
		if err := rows.Scan(&d.Date, &d.Sessions, &d.Burned, &d.Cache); err != nil {
			return nil, err
		}
		dailyMap[d.Date] = d
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	var daily []DailyStats
	current := startOfMonth

	for !current.After(now) {
		dateStr := current.Format("2006-01-02")

		if d, exists := dailyMap[dateStr]; exists {
			daily = append(daily, d)
		} else {
			daily = append(daily, DailyStats{
				Date:     dateStr,
				Sessions: 0,
				Burned:   0,
				Cache:    0,
			})
		}

		current = current.AddDate(0, 0, 1)
	}

	return daily, nil
}
