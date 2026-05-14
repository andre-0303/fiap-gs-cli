package storage_test

import (
	"os"
	"testing"
	"time"

	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/andre-0303/fiap-gs/internal/storage"
)

// inTempDir switches the working directory to a temp dir for the duration of the test.
// Required because storage.Load/Save operate on CWD/gs-project.json.
func inTempDir(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
}

func TestLoadMissingFile(t *testing.T) {
	inTempDir(t)

	_, err := storage.Load()
	if err != storage.ErrNotFound {
		t.Errorf("Load() = %v, want ErrNotFound", err)
	}
}

func TestLoadCorruptedFile(t *testing.T) {
	inTempDir(t)

	if err := os.WriteFile(storage.Filename, []byte("not valid json {{"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := storage.Load()
	if err != storage.ErrCorrupted {
		t.Errorf("Load() = %v, want ErrCorrupted", err)
	}
}

func TestSaveAndLoad(t *testing.T) {
	inTempDir(t)

	state := &domain.State{
		Project: domain.Project{
			Name:      "Test Project",
			Type:      domain.TypeGS1,
			Semester:  "2025.1",
			Deadline:  time.Now().Add(72 * time.Hour).UTC().Truncate(time.Second),
			CreatedAt: time.Now().UTC().Truncate(time.Second),
		},
		Deliveries: domain.DefaultDeliveries(),
		Tasks:      []domain.Task{},
	}

	if err := storage.Save(state); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("Load() after Save() error = %v", err)
	}
	if loaded.Project.Name != state.Project.Name {
		t.Errorf("Project.Name = %q, want %q", loaded.Project.Name, state.Project.Name)
	}
	if len(loaded.Deliveries) != len(state.Deliveries) {
		t.Errorf("Deliveries count = %d, want %d", len(loaded.Deliveries), len(state.Deliveries))
	}
	if len(loaded.Tasks) != 0 {
		t.Errorf("Tasks count = %d, want 0", len(loaded.Tasks))
	}
}

func TestExists(t *testing.T) {
	inTempDir(t)

	if storage.Exists() {
		t.Error("Exists() = true before file created, want false")
	}

	state := &domain.State{Tasks: []domain.Task{}, Deliveries: []domain.DeliveryItem{}}
	if err := storage.Save(state); err != nil {
		t.Fatal(err)
	}

	if !storage.Exists() {
		t.Error("Exists() = false after Save(), want true")
	}
}

func TestAtomicWrite(t *testing.T) {
	inTempDir(t)

	state := &domain.State{
		Project:    domain.Project{Name: "v1"},
		Tasks:      []domain.Task{},
		Deliveries: []domain.DeliveryItem{},
	}
	_ = storage.Save(state)

	state.Project.Name = "v2"
	if err := storage.Save(state); err != nil {
		t.Fatalf("second Save() error = %v", err)
	}

	// Temp file must not exist after successful rename
	if _, err := os.Stat(storage.Filename + ".tmp"); err == nil {
		t.Error("temp file still exists after successful Save()")
	}

	loaded, _ := storage.Load()
	if loaded.Project.Name != "v2" {
		t.Errorf("Project.Name after overwrite = %q, want v2", loaded.Project.Name)
	}
}
