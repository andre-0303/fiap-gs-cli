package domain_test

import (
	"testing"

	"github.com/andre-0303/fiap-gs/internal/domain"
)

func TestDefaultDeliveriesNotEmpty(t *testing.T) {
	items := domain.DefaultDeliveries()
	if len(items) == 0 {
		t.Fatal("DefaultDeliveries() returned empty slice")
	}
}

func TestDefaultDeliveriesHaveRequiredFields(t *testing.T) {
	for _, item := range domain.DefaultDeliveries() {
		if item.ID == "" {
			t.Errorf("item %q has empty ID", item.Title)
		}
		if item.Category == "" {
			t.Errorf("item %q has empty Category", item.Title)
		}
		if item.Title == "" {
			t.Errorf("item with ID %q has empty Title", item.ID)
		}
	}
}

func TestDefaultDeliveriesNoDuplicateIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, item := range domain.DefaultDeliveries() {
		if seen[item.ID] {
			t.Errorf("duplicate ID %q in DefaultDeliveries()", item.ID)
		}
		seen[item.ID] = true
	}
}

func TestDefaultDeliveriesAllCategoriesPresent(t *testing.T) {
	cats := map[string]bool{}
	for _, item := range domain.DefaultDeliveries() {
		cats[item.Category] = true
	}
	for _, expected := range domain.Categories() {
		if !cats[expected] {
			t.Errorf("category %q not found in DefaultDeliveries()", expected)
		}
	}
}

func TestDefaultDeliveriesHasCriticalPerCategory(t *testing.T) {
	critByCategory := map[string]bool{}
	for _, item := range domain.DefaultDeliveries() {
		if item.Critical {
			critByCategory[item.Category] = true
		}
	}
	for _, cat := range domain.Categories() {
		if !critByCategory[cat] {
			t.Errorf("no critical item in category %q", cat)
		}
	}
}

func TestDefaultDeliveriesAllNotCompleted(t *testing.T) {
	for _, item := range domain.DefaultDeliveries() {
		if item.Completed {
			t.Errorf("item %q starts as completed, want false", item.ID)
		}
	}
}

func TestCategories(t *testing.T) {
	cats := domain.Categories()
	if len(cats) == 0 {
		t.Fatal("Categories() returned empty slice")
	}
	expected := map[string]bool{
		domain.CategoryPitch:     true,
		domain.CategoryModelagem: true,
		domain.CategoryFigma:     true,
	}
	for _, c := range cats {
		if !expected[c] {
			t.Errorf("unexpected category %q", c)
		}
	}
}
