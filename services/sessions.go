// Package services manage the services of the application
package services

import (
	"log"
	"time"

	"codepulse-backend/models"

	"gorm.io/gorm"
)

type SessionService struct {
	db       *gorm.DB
	maxGap   time.Duration
	interval time.Duration
}

func NewSessionService(db *gorm.DB, maxGap, interval time.Duration) *SessionService {
	return &SessionService{
		db:       db,
		maxGap:   maxGap,
		interval: interval,
	}
}

func (s *SessionService) ProcessHeartbeat(hb models.Heartbeat) error {
	if err := s.db.Create(&hb).Error; err != nil {
		return err
	}

	hbTime := time.Unix(hb.Timestamp, 0).UTC()

	// Find the latest session for this extension + project
	var last models.CodingSession
	err := s.db.Where("extension = ? AND project = ?", hb.Extension, hb.Project).
		Order("ended_at DESC").
		First(&last).Error

	if err == gorm.ErrRecordNotFound {
		return s.createSession(hb, hbTime)
	}

	if err != nil {
		return err
	}

	// Within gap threshold -> extend; otherwise -> new session
	gap := hbTime.Sub(last.EndedAt)
	if gap >= 0 && gap <= s.maxGap {
		last.EndedAt = hbTime
		last.Beats += 1
		last.Duration += int(s.interval.Seconds())
		return s.db.Save(&last).Error
	}

	return s.createSession(hb, hbTime)
}

func (s *SessionService) createSession(hb models.Heartbeat, t time.Time) error {
	return s.db.Create(&models.CodingSession{
		Extension: hb.Extension,
		Project:   hb.Project,
		StartedAt: t,
		EndedAt:   t,
		Duration:  int(s.interval.Seconds()),
		Beats:     1,
	}).Error
}

func (s *SessionService) RebuildAll() error {
	log.Printf("Rebuilding all sessions...")

	if err := s.db.Exec("DELETE FROM coding_sessions").Error; err != nil {
		return err
	}

	var heartbeats []models.Heartbeat

	if len(heartbeats) == 0 {
		log.Println("No heartbeats found")
		return nil
	}

	type key struct {
		ext, project string
	}

	var cur key

	var session *models.CodingSession

	flush := func() {
		if session != nil {
			s.db.Create(session)
		}
	}

	for _, hb := range heartbeats {
		k := key{hb.Extension, hb.Project}
		t := time.Unix(hb.Timestamp, 0).UTC()

		if k != cur {
			flush()
			cur = k
			session = &models.CodingSession{
				Extension: hb.Extension,
				Project:   hb.Project,
				StartedAt: t,
				EndedAt:   t,
				Duration:  int(s.interval.Seconds()),
				Beats:     1,
			}
			continue

		}
		gap := t.Sub(session.EndedAt)
		if gap >= 0 && gap <= s.maxGap {
			session.EndedAt = t
			session.Duration += int(s.interval.Seconds())
			session.Beats++
		} else {
			flush()
			session = &models.CodingSession{
				Extension: hb.Extension,
				Project:   hb.Project,
				StartedAt: t,
				EndedAt:   t,
				Duration:  int(s.interval.Seconds()),
				Beats:     1,
			}
		}
	}
	flush()

	log.Println("Rebuild complete")
	return nil
}
