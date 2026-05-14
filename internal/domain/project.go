package domain

import "time"

type ProjectType string

const (
	TypeGS1       ProjectType = "GS1"
	TypeGS2       ProjectType = "GS2"
	TypeChallenge ProjectType = "Challenge"
)

// Project holds metadata for a GS project.
type Project struct {
	Name      string      `json:"name"`
	Type      ProjectType `json:"type"`
	Semester  string      `json:"semester"`
	Deadline  time.Time   `json:"deadline"`
	CreatedAt time.Time   `json:"created_at"`
}

// State is the root structure persisted in gs-project.json.
type State struct {
	Project    Project        `json:"project"`
	Deliveries []DeliveryItem `json:"deliveries"`
	Tasks      []Task         `json:"tasks"`
}

func (s *State) OverallProgress() int {
	if len(s.Deliveries) == 0 {
		return 0
	}
	done := 0
	for _, d := range s.Deliveries {
		if d.Completed {
			done++
		}
	}
	return done * 100 / len(s.Deliveries)
}

func (s *State) ProgressByCategory(category string) int {
	var total, done int
	for _, d := range s.Deliveries {
		if d.Category == category {
			total++
			if d.Completed {
				done++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return done * 100 / total
}

// CriticalPending returns incomplete items flagged as critical.
func (s *State) CriticalPending() []DeliveryItem {
	var result []DeliveryItem
	for _, d := range s.Deliveries {
		if d.Critical && !d.Completed {
			result = append(result, d)
		}
	}
	return result
}

// NonCriticalPending returns incomplete items not flagged as critical.
func (s *State) NonCriticalPending() []DeliveryItem {
	var result []DeliveryItem
	for _, d := range s.Deliveries {
		if !d.Critical && !d.Completed {
			result = append(result, d)
		}
	}
	return result
}

func (p *Project) HoursRemaining() float64 {
	return time.Until(p.Deadline).Hours()
}

func (p *Project) DaysRemaining() int {
	h := p.HoursRemaining()
	if h <= 0 {
		return 0
	}
	return int(h / 24)
}

func (p *Project) IsExpired() bool {
	return time.Now().After(p.Deadline)
}
