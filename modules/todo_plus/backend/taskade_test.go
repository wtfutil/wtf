package backend

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/olebedev/config"
)

func newTestTaskade(t *testing.T, handler http.HandlerFunc) *Taskade {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return &Taskade{
		apiKey:   "test-token",
		baseURL:  srv.URL,
		client:   srv.Client(),
		projects: []interface{}{"p1"},
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, v interface{}) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTaskade_Setup(t *testing.T) {
	cfg, err := config.ParseYaml("apiKey: abc\nprojects:\n  - p1\n  - p2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	todo := &Taskade{}
	todo.Setup(cfg)

	if todo.apiKey != "abc" {
		t.Errorf("expected apiKey abc, got %q", todo.apiKey)
	}
	if todo.baseURL != taskadeAPIURL {
		t.Errorf("expected baseURL %q, got %q", taskadeAPIURL, todo.baseURL)
	}
	if todo.Title() != "Taskade" {
		t.Errorf("expected title Taskade, got %q", todo.Title())
	}

	sources := todo.Sources()
	if len(sources) != 2 || sources[0] != "p1" || sources[1] != "p2" {
		t.Errorf("expected sources [p1 p2], got %v", sources)
	}
}

func TestTaskade_LoadTasks(t *testing.T) {
	todo := newTestTaskade(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/projects/p1/tasks" {
			t.Errorf("expected path /projects/p1/tasks, got %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("expected Bearer token, got %q", got)
		}
		if got := r.URL.Query().Get("limit"); got != "1000" {
			t.Errorf("expected limit=1000, got %q", got)
		}

		switch r.URL.Query().Get("after") {
		case "":
			writeJSON(t, w, map[string]interface{}{
				"ok": true,
				"items": []map[string]interface{}{
					{"id": "root", "text": "Project title", "completed": false},
					{"id": "t1", "text": "Open task", "parentId": "root", "completed": false},
					{"id": "t2", "text": "Done task", "parentId": "root", "completed": true},
					{"id": "t3", "text": " ", "parentId": "root", "completed": false},
				},
				"hasMore":    true,
				"nextCursor": "t3",
			})
		case "t3":
			writeJSON(t, w, map[string]interface{}{
				"ok": true,
				"items": []map[string]interface{}{
					{"id": "t4", "text": "Subtask", "parentId": "t1", "completed": false},
				},
				"hasMore":    false,
				"nextCursor": nil,
			})
		default:
			t.Errorf("unexpected cursor %q", r.URL.Query().Get("after"))
		}
	})

	tasks, err := todo.LoadTasks("p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d: %v", len(tasks), tasks)
	}
	if tasks[0].ID != "p1/t1" || tasks[0].Name != "Open task" || tasks[0].Completed {
		t.Errorf("unexpected first task: %+v", tasks[0])
	}
	if tasks[1].ID != "p1/t4" || tasks[1].Name != "Subtask" {
		t.Errorf("unexpected second task: %+v", tasks[1])
	}
}

func TestTaskade_GetProject(t *testing.T) {
	todo := newTestTaskade(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/projects/p1":
			writeJSON(t, w, map[string]interface{}{
				"ok":   true,
				"item": map[string]interface{}{"id": "p1", "name": "Launch plan"},
			})
		case "/projects/p1/tasks":
			writeJSON(t, w, map[string]interface{}{
				"ok": true,
				"items": []map[string]interface{}{
					{"id": "root", "text": "Launch plan"},
					{"id": "t1", "text": "Write the notes", "parentId": "root"},
				},
				"hasMore":    false,
				"nextCursor": nil,
			})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	projects := todo.BuildProjects()
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(projects))
	}

	proj := projects[0]
	if proj.Err != nil {
		t.Fatalf("unexpected error: %v", proj.Err)
	}
	if proj.ID != "p1" || proj.Name != "Launch plan" || proj.Index != -1 {
		t.Errorf("unexpected project: %+v", proj)
	}
	if len(proj.Tasks) != 1 || proj.Tasks[0].Name != "Write the notes" {
		t.Errorf("unexpected tasks: %v", proj.Tasks)
	}
}

func TestTaskade_GetProjectError(t *testing.T) {
	todo := newTestTaskade(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		writeJSON(t, w, map[string]interface{}{
			"ok":      false,
			"message": "Document not found",
		})
	})

	proj := todo.GetProject("missing")
	if proj.Err == nil {
		t.Fatal("expected an error")
	}
	if proj.Err.Error() != "taskade: 404 Not Found: Document not found" {
		t.Errorf("unexpected error: %v", proj.Err)
	}
	if proj.Name != "missing" {
		t.Errorf("expected the project ID as the name, got %q", proj.Name)
	}
}

func TestTaskade_ErrorWithoutMessage(t *testing.T) {
	todo := newTestTaskade(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, err := todo.LoadTasks("p1")
	if err == nil || err.Error() != "taskade: 401 Unauthorized" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTaskade_CloseTask(t *testing.T) {
	var called atomic.Bool
	todo := newTestTaskade(t, func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/projects/p1/tasks/t1/complete" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("expected Bearer token, got %q", got)
		}
		writeJSON(t, w, map[string]interface{}{"ok": true})
	})

	if err := todo.CloseTask(&Task{ID: "p1/t1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called.Load() {
		t.Error("expected a request")
	}
	if err := todo.CloseTask(nil); err != nil {
		t.Errorf("unexpected error for a nil task: %v", err)
	}
}

func TestTaskade_DeleteTask(t *testing.T) {
	var called atomic.Bool
	todo := newTestTaskade(t, func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/projects/p1/tasks/t1" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		writeJSON(t, w, map[string]interface{}{"ok": true})
	})

	if err := todo.DeleteTask(&Task{ID: "p1/t1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called.Load() {
		t.Error("expected a request")
	}
	if err := todo.DeleteTask(nil); err != nil {
		t.Errorf("unexpected error for a nil task: %v", err)
	}
}
