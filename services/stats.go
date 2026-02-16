// Package services manage the stats of the application
package services

import (
	"fmt"
	"time"

	"codepulse-backend/models"

	"gorm.io/gorm"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(db *gorm.DB) *StatsService {
	return &StatsService{db: db}
}

func (s *StatsService) Today() ([]models.LanguageStat, int, error) {
	start := todayUTC()
	return s.statsBetween(start, time.Now().UTC())
}

func (s *StatsService) Daily(days int) ([]models.DailyStat, error) {
	since := time.Now().UTC().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	type row struct {
		Day       time.Time
		Extension string
		Total     int
	}

	var rows []row
	err := s.db.Model(&models.CodingSession{}).
		Select("DATE(started_at) as day, extension, SUM(duration) as total").
		Where("started_at >= ?", since).
		Group("day, extension").
		Order("day DESC, total DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	dayMap := make(map[string]*models.DailyStat)
	var order []string

	for _, r := range rows {
		d := r.Day.Format("2006-01-02")
		ds, ok := dayMap[d]

		if !ok {
			ds = &models.DailyStat{Date: d}
			dayMap[d] = ds
			order = append(order, d)
		}

		ds.Stats = append(ds.Stats, models.LanguageStat{
			Extension: r.Extension,
			Language:  models.LangFromExt(r.Extension),
			Seconds:   r.Total,
			Readable:  models.FormatDuration(r.Total),
		})
		ds.TotalSeconds += r.Total
	}

	result := make([]models.DailyStat, 0, len(order))
	for _, d := range order {
		ds := dayMap[d]
		ds.TotalReadable = models.FormatDuration(ds.TotalSeconds)
		result = append(result, *ds)
	}
	return result, nil
}

func (s *StatsService) Projects(days int) ([]models.ProjectStat, error) {
	since := time.Now().UTC().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	type row struct {
		Project string
		Total   int
	}

	var rows []row

	err := s.db.Model(&models.CodingSession{}).
		Select("project, SUM(duration) as total").
		Where("started_at >= ? AND project  != ''", since).
		Group("project").
		Order("total DESC").
		Limit(20).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	stats := make([]models.ProjectStat, len(rows))
	for i, r := range rows {
		stats[i] = models.ProjectStat{
			Project:      r.Project,
			TotalSeconds: r.Total,
			Readable:     models.FormatDuration(r.Total),
		}
	}
	return stats, nil
}

func (s *StatsService) Weekly() (map[string]interface{}, error) {
	now := time.Now().UTC()
	thisWeek := now.AddDate(0, 0, -int(now.Weekday())).Truncate(24 * time.Hour)
	lastWeek := thisWeek.AddDate(0, 0, -7)

	thisStats, thisTotal, err := s.statsBetween(thisWeek, now)
	if err != nil {
		return nil, err
	}

	lastStats, lastTotal, err := s.statsBetween(lastWeek, thisWeek)
	if err != nil {
		return nil, err
	}

	var change float64
	if lastTotal > 0 {
		change = float64(thisTotal-lastTotal) / float64(lastTotal) * 100
	}

	return map[string]interface{}{
		"this_week": map[string]interface{}{
			"stats":          thisStats,
			"total_seconds":  thisTotal,
			"total_readable": models.FormatDuration(lastTotal),
		},
		"last_week": map[string]interface{}{
			"stats":          lastStats,
			"total_seconds":  lastTotal,
			"total_readable": models.FormatDuration(thisTotal),
		},
		"change_percent": fmt.Sprintf("%.1f%%", change),
	}, nil
}

// ---- Internal ----

func (s *StatsService) statsBetween(from, to time.Time) ([]models.LanguageStat, int, error) {
	type row struct {
		Extension string
		Total     int
	}

	var rows []row
	err := s.db.Model(&models.CodingSession{}).
		Select("extension, SUM(duration) as total").
		Where("started_at >= ? AND started_at < ?", from, to).
		Group("extension").
		Order("total DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	var stats []models.LanguageStat
	var total int
	for _, r := range rows {
		total += r.Total
		stats = append(stats, models.LanguageStat{
			Extension: r.Extension,
			Language:  models.LangFromExt(r.Extension),
			Seconds:   r.Total,
			Readable:  models.FormatDuration(r.Total),
		})
	}
	return stats, total, nil
}

func todayUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
