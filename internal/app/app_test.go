package app_test

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/andre-0303/fiap-gs/internal/app"
	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/andre-0303/fiap-gs/internal/storage"
)

// inTempDir switches CWD to a fresh temp dir for each test (sequential, not parallel).
func inTempDir(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	_ = os.Chdir(tmp)
	t.Cleanup(func() { _ = os.Chdir(orig) })
}

func defaultInitParams() app.InitParams {
	return app.InitParams{
		Name:     "GS Test",
		Deadline: time.Now().Add(7 * 24 * time.Hour),
		Type:     domain.TypeGS1,
		Semester: "2025.1",
	}
}

func setupProject(t *testing.T) {
	t.Helper()
	inTempDir(t)
	if err := app.InitProject(defaultInitParams()); err != nil {
		t.Fatalf("setupProject: %v", err)
	}
}

// — InitProject —

func TestInitProject_Success(t *testing.T) {
	inTempDir(t)

	if err := app.InitProject(defaultInitParams()); err != nil {
		t.Fatalf("InitProject() error = %v", err)
	}
	if !storage.Exists() {
		t.Error("gs-project.json not created")
	}

	state, err := storage.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if state.Project.Name != "GS Test" {
		t.Errorf("Project.Name = %q, want GS Test", state.Project.Name)
	}
	if len(state.Deliveries) == 0 {
		t.Error("Deliveries empty, want default items")
	}
}

func TestInitProject_EmptyName(t *testing.T) {
	inTempDir(t)

	p := defaultInitParams()
	p.Name = ""
	if err := app.InitProject(p); err == nil {
		t.Error("InitProject(empty name) = nil, want error")
	}
}

func TestInitProject_NameTooLong(t *testing.T) {
	inTempDir(t)

	p := defaultInitParams()
	for len(p.Name) <= 100 {
		p.Name += "x"
	}
	if err := app.InitProject(p); err == nil {
		t.Error("InitProject(name>100) = nil, want error")
	}
}

func TestInitProject_AlreadyExists(t *testing.T) {
	inTempDir(t)

	_ = app.InitProject(defaultInitParams())
	err := app.InitProject(defaultInitParams())

	if !errors.Is(err, app.ErrProjectExists) {
		t.Errorf("second InitProject() = %v, want ErrProjectExists", err)
	}
}

// — Validate —

func TestValidate_HasCriticalPending(t *testing.T) {
	setupProject(t)

	result, err := app.Validate()
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if result.ProjectName != "GS Test" {
		t.Errorf("ProjectName = %q, want GS Test", result.ProjectName)
	}
	if len(result.Critical) == 0 {
		t.Error("Critical empty, want items from default deliveries")
	}
	if result.IsExpired {
		t.Error("IsExpired = true for future deadline, want false")
	}
	if result.OverallProgress != 0 {
		t.Errorf("OverallProgress = %d, want 0 on fresh project", result.OverallProgress)
	}
}

// — ToggleDelivery —

func TestToggleDelivery(t *testing.T) {
	setupProject(t)

	id := domain.DefaultDeliveries()[0].ID

	done, err := app.ToggleDelivery(id)
	if err != nil {
		t.Fatalf("first ToggleDelivery() error = %v", err)
	}
	if !done {
		t.Error("first toggle = false, want true")
	}

	done, err = app.ToggleDelivery(id)
	if err != nil {
		t.Fatalf("second ToggleDelivery() error = %v", err)
	}
	if done {
		t.Error("second toggle = true, want false")
	}
}

func TestToggleDelivery_NotFound(t *testing.T) {
	setupProject(t)

	_, err := app.ToggleDelivery("nonexistent-id")
	if !errors.Is(err, app.ErrDeliveryNotFound) {
		t.Errorf("ToggleDelivery(bad id) = %v, want ErrDeliveryNotFound", err)
	}
}

// — Task CRUD —

func TestAddTask_Success(t *testing.T) {
	setupProject(t)

	task, err := app.AddTask(app.AddTaskParams{Title: "Design DB", Assignee: "Alice"})
	if err != nil {
		t.Fatalf("AddTask() error = %v", err)
	}
	if task.ID == "" {
		t.Error("task.ID is empty")
	}
	if task.Status != domain.StatusPending {
		t.Errorf("task.Status = %q, want pending", task.Status)
	}
}

func TestAddTask_EmptyTitle(t *testing.T) {
	setupProject(t)

	_, err := app.AddTask(app.AddTaskParams{Title: "", Assignee: "Alice"})
	if err == nil {
		t.Error("AddTask(empty title) = nil, want error")
	}
}

func TestAddTask_EmptyAssignee(t *testing.T) {
	setupProject(t)

	_, err := app.AddTask(app.AddTaskParams{Title: "Task", Assignee: ""})
	if err == nil {
		t.Error("AddTask(empty assignee) = nil, want error")
	}
}

func TestListTasks_Filter(t *testing.T) {
	setupProject(t)

	_, _ = app.AddTask(app.AddTaskParams{Title: "T1", Assignee: "Alice"})
	_, _ = app.AddTask(app.AddTaskParams{Title: "T2", Assignee: "Bob"})

	all, _ := app.ListTasks("", "")
	if len(all) != 2 {
		t.Errorf("ListTasks(all) = %d, want 2", len(all))
	}

	byAssignee, _ := app.ListTasks("", "Alice")
	if len(byAssignee) != 1 {
		t.Errorf("ListTasks(Alice) = %d, want 1", len(byAssignee))
	}

	byStatus, _ := app.ListTasks(domain.StatusPending, "")
	if len(byStatus) != 2 {
		t.Errorf("ListTasks(pending) = %d, want 2", len(byStatus))
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	setupProject(t)

	task, _ := app.AddTask(app.AddTaskParams{Title: "T", Assignee: "A"})

	if err := app.UpdateTaskStatus(task.ID, domain.StatusDone); err != nil {
		t.Fatalf("UpdateTaskStatus() error = %v", err)
	}

	tasks, _ := app.ListTasks("", "")
	if tasks[0].Status != domain.StatusDone {
		t.Errorf("Status after update = %q, want done", tasks[0].Status)
	}
}

func TestUpdateTaskStatus_InvalidStatus(t *testing.T) {
	setupProject(t)

	task, _ := app.AddTask(app.AddTaskParams{Title: "T", Assignee: "A"})
	if err := app.UpdateTaskStatus(task.ID, "bad_status"); err == nil {
		t.Error("UpdateTaskStatus(bad_status) = nil, want error")
	}
}

func TestUpdateTaskStatus_NotFound(t *testing.T) {
	setupProject(t)

	err := app.UpdateTaskStatus("nonexistent", domain.StatusDone)
	if !errors.Is(err, app.ErrTaskNotFound) {
		t.Errorf("UpdateTaskStatus(bad id) = %v, want ErrTaskNotFound", err)
	}
}

func TestRemoveTask(t *testing.T) {
	setupProject(t)

	task, _ := app.AddTask(app.AddTaskParams{Title: "T", Assignee: "A"})

	if err := app.RemoveTask(task.ID); err != nil {
		t.Fatalf("RemoveTask() error = %v", err)
	}

	tasks, _ := app.ListTasks("", "")
	if len(tasks) != 0 {
		t.Errorf("tasks after remove = %d, want 0", len(tasks))
	}
}

func TestRemoveTask_NotFound(t *testing.T) {
	setupProject(t)

	err := app.RemoveTask("nonexistent")
	if !errors.Is(err, app.ErrTaskNotFound) {
		t.Errorf("RemoveTask(bad id) = %v, want ErrTaskNotFound", err)
	}
}
