package projects

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetTopProjects(limit int) ([]ProjectSummary, error) {
	query := `
		select 
			p.id,
			coalesce(p.name, '') as name,
			p.worktree,
			count(case when s.parent_id is null then s.id end) as sessions,
			count(distinct case
				when
					json_valid(s.model)
						then
							coalesce(
								json_extract(
									s.model,
									'$.providerID'
								), '') || '/' || json_extract(s.model, '$.id'
							)
				else s.model
			end) as models,
			coalesce(SUM(s.tokens_input + s.tokens_output + s.tokens_reasoning), 0) as burned,
			coalesce(SUM(s.tokens_cache_read + s.tokens_cache_write), 0) as cache
		from
			project p
		left join
			session_v2 s on s.project_id = p.id
		group by
			p.id
		having
			sessions > 0
		order by
			burned desc
		limit ?
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("query top projects: %w", err)
	}
	defer rows.Close()

	var projects []ProjectSummary
	for rows.Next() {
		var p ProjectSummary
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Worktree,
			&p.Sessions,
			&p.Models,
			&p.Burned,
			&p.Cache,
		); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return projects, nil
}

func (r *Repository) GetProjectDetails(projectID string) (*ProjectDetails, error) {
	summary, err := r.getProjectSummary(projectID)
	if err != nil {
		return nil, err
	}

	periods, err := r.getProjectPeriodStats(projectID)
	if err != nil {
		return nil, err
	}

	models, err := r.getProjectModelStats(projectID)
	if err != nil {
		return nil, err
	}

	return &ProjectDetails{
		Project: summary,
		Periods: periods,
		Models:  models,
	}, nil
}

func (r *Repository) getProjectSummary(projectID string) (*ProjectSummary, error) {
	query := `
		select 
			p.id,
			coalesce(p.name, '') as name,
			p.worktree,
			count(case when s.parent_id is null then s.id end) as sessions,
			count(DISTINCT case
				when json_valid(s.model) then coalesce(json_extract(s.model, '$.providerID'), '') || '/' || json_extract(s.model, '$.id')
				else s.model
			end) as models,
			coalesce(SUM(s.tokens_input + s.tokens_output + s.tokens_reasoning), 0) as burned,
			coalesce(SUM(s.tokens_cache_read + s.tokens_cache_write), 0) as cache
		from
			project p
		left join
			session_v2 s on s.project_id = p.id
		where
			p.id = ?
		group by
			p.id
	`

	var p ProjectSummary
	err := r.db.QueryRow(query, projectID).Scan(
		&p.ID,
		&p.Name,
		&p.Worktree,
		&p.Sessions,
		&p.Models,
		&p.Burned,
		&p.Cache,
	)
	if err != nil {
		return nil, fmt.Errorf("query project summary: %w", err)
	}

	return &p, nil
}

func (r *Repository) getProjectPeriodStats(projectID string) ([]ProjectPeriodStats, error) {
	now := time.Now()

	today, err := r.getStatsForPeriod(projectID, "today", r.getStartOfDay(now), now)
	if err != nil {
		return nil, err
	}

	yesterday, err := r.getStatsForPeriod(projectID, "yesterday",
		r.getStartOfDay(now.AddDate(0, 0, -1)),
		r.getStartOfDay(now))
	if err != nil {
		return nil, err
	}

	week, err := r.getStatsForPeriod(projectID, "week", r.getStartOfWeek(now), now)
	if err != nil {
		return nil, err
	}

	month, err := r.getStatsForPeriod(projectID, "month", r.getStartOfMonth(now), now)
	if err != nil {
		return nil, err
	}

	return []ProjectPeriodStats{today, yesterday, week, month}, nil
}

func (r *Repository) getStatsForPeriod(projectID, period string, start, end time.Time) (ProjectPeriodStats, error) {
	startMs := start.UnixMilli()
	endMs := end.UnixMilli()

	query := `
		select 
			count(case when parent_id is null then id end) as sessions,
			count(DISTINCT case
				when json_valid(model) then coalesce(json_extract(model, '$.providerID'), '') || '/' || json_extract(model, '$.id')
				else model
			end) as models,
			coalesce(SUM(tokens_input + tokens_output + tokens_reasoning), 0) as burned,
			coalesce(SUM(tokens_cache_read + tokens_cache_write), 0) as cache,
			coalesce(SUM(
				tokens_input
				+ tokens_output
				+ tokens_reasoning
				+ tokens_cache_read
				+ tokens_cache_write
			), 0) as total
		from
			session_v2
		where
			project_id = ? 
		and
			time_created >= ? 
		and
			time_created < ?
	`

	var p ProjectPeriodStats
	p.Period = period

	err := r.db.QueryRow(query, projectID, startMs, endMs).Scan(
		&p.Sessions,
		&p.Models,
		&p.Burned,
		&p.Cache,
		&p.Total,
	)
	if err != nil {
		return p, fmt.Errorf("query stats for %s: %w", period, err)
	}

	return p, nil
}

func (r *Repository) getProjectModelStats(projectID string) ([]ProjectModelStats, error) {
	query := `
		select 
			coalesce(model, 'unknown') as model,
			count(id) as sessions,
			coalesce(SUM(tokens_input + tokens_output + tokens_reasoning), 0) as burned
		from
			session_v2
		where
			project_id = ?
		group by
			model
		order by
			burned desc
	`

	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("query project models: %w", err)
	}
	defer rows.Close()

	modelsByName := make(map[string]*ProjectModelStats)
	for rows.Next() {
		var sessions int
		var burned int64
		var rawModel string
		if err := rows.Scan(&rawModel, &sessions, &burned); err != nil {
			return nil, fmt.Errorf("scan project model: %w", err)
		}

		modelInfo, err := parseModel(rawModel)
		if err != nil {
			modelInfo = ModelInfo{ID: rawModel}
		}

		key := modelInfo.DisplayName()
		if existing, ok := modelsByName[key]; ok {
			existing.Sessions += sessions
			existing.Burned += burned
			continue
		}

		modelsByName[key] = &ProjectModelStats{
			Model:    modelInfo.ID,
			Provider: modelInfo.ProviderID,
			Sessions: sessions,
			Burned:   burned,
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	models := make([]ProjectModelStats, 0, len(modelsByName))
	for _, model := range modelsByName {
		models = append(models, *model)
	}
	sort.Slice(models, func(i, j int) bool {
		return models[i].Burned > models[j].Burned
	})

	return models, nil
}

func (r *Repository) getStartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func (r *Repository) getStartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	start := t.AddDate(0, 0, -weekday+1)
	return r.getStartOfDay(start)
}

func (r *Repository) getStartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func parseModel(raw string) (ModelInfo, error) {
	var model ModelInfo

	if raw == "" {
		return model, fmt.Errorf("parse model: no raw data")
	}

	if err := json.Unmarshal([]byte(raw), &model); err != nil {
		return model, fmt.Errorf("parse model: %w", err)
	}
	if model.ID == "" {
		return model, fmt.Errorf("parse model: missing id")
	}

	return model, nil
}
