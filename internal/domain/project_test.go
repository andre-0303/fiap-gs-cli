package domain_test

import (
	"testing"
	"time"

	"github.com/andre-0303/fiap-gs/internal/domain"
)

func makeDeliveries(specs []struct{ critical, completed bool }) []domain.DeliveryItem {
	items := make([]domain.DeliveryItem, len(specs))
	for i, s := range specs {
		items[i] = domain.DeliveryItem{Critical: s.critical, Completed: s.completed}
	}
	return items
}

func TestOverallProgress(t *testing.T) {
	tests := []struct {
		name       string
		deliveries []domain.DeliveryItem
		want       int
	}{
		{"empty", nil, 0},
		{"none done", makeDeliveries([]struct{ critical, completed bool }{{false, false}, {false, false}}), 0},
		{"half done", makeDeliveries([]struct{ critical, completed bool }{{false, true}, {false, false}}), 50},
		{"all done", makeDeliveries([]struct{ critical, completed bool }{{false, true}, {false, true}}), 100},
		{"rounding 1 of 3", makeDeliveries([]struct{ critical, completed bool }{{false, true}, {false, false}, {false, false}}), 33},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := &domain.State{Deliveries: tc.deliveries}
			if got := s.OverallProgress(); got != tc.want {
				t.Errorf("OverallProgress() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestProgressByCategory(t *testing.T) {
	s := &domain.State{
		Deliveries: []domain.DeliveryItem{
			{Category: domain.CategoryPitch, Completed: true},
			{Category: domain.CategoryPitch, Completed: false},
			{Category: domain.CategoryModelagem, Completed: true},
		},
	}

	if got := s.ProgressByCategory(domain.CategoryPitch); got != 50 {
		t.Errorf("Pitch progress = %d, want 50", got)
	}
	if got := s.ProgressByCategory(domain.CategoryModelagem); got != 100 {
		t.Errorf("Modelagem progress = %d, want 100", got)
	}
	if got := s.ProgressByCategory(domain.CategoryFigma); got != 0 {
		t.Errorf("Figma progress (empty) = %d, want 0", got)
	}
}

func TestCriticalPending(t *testing.T) {
	s := &domain.State{
		Deliveries: []domain.DeliveryItem{
			{ID: "a", Critical: true, Completed: false},  // critical pending — should appear
			{ID: "b", Critical: true, Completed: true},   // critical done — excluded
			{ID: "c", Critical: false, Completed: false}, // non-critical — excluded
		},
	}

	got := s.CriticalPending()
	if len(got) != 1 || got[0].ID != "a" {
		t.Errorf("CriticalPending() = %v, want 1 item with ID 'a'", got)
	}
}

func TestNonCriticalPending(t *testing.T) {
	s := &domain.State{
		Deliveries: []domain.DeliveryItem{
			{ID: "a", Critical: true, Completed: false},  // critical — excluded
			{ID: "b", Critical: false, Completed: false}, // non-critical pending — should appear
			{ID: "c", Critical: false, Completed: true},  // done — excluded
		},
	}

	got := s.NonCriticalPending()
	if len(got) != 1 || got[0].ID != "b" {
		t.Errorf("NonCriticalPending() = %v, want 1 item with ID 'b'", got)
	}
}

func TestProjectIsExpired(t *testing.T) {
	future := domain.Project{Deadline: time.Now().Add(72 * time.Hour)}
	if future.IsExpired() {
		t.Error("IsExpired() = true for future deadline, want false")
	}

	past := domain.Project{Deadline: time.Now().Add(-24 * time.Hour)}
	if !past.IsExpired() {
		t.Error("IsExpired() = false for past deadline, want true")
	}
}

func TestProjectDaysRemaining(t *testing.T) {
	p := domain.Project{Deadline: time.Now().Add(72 * time.Hour)}
	if got := p.DaysRemaining(); got < 2 || got > 3 {
		t.Errorf("DaysRemaining() = %d, want 2 or 3", got)
	}

	expired := domain.Project{Deadline: time.Now().Add(-48 * time.Hour)}
	if got := expired.DaysRemaining(); got != 0 {
		t.Errorf("DaysRemaining() for expired = %d, want 0", got)
	}
}
