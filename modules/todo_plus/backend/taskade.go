package backend

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/olebedev/config"
)

const taskadeAPIURL = "https://www.taskade.com/api/v1"

// Taskade reads the open tasks of Taskade projects through the Taskade REST API v1
type Taskade struct {
	apiKey   string
	baseURL  string
	client   *http.Client
	projects []interface{}
}

type taskadeTask struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	ParentID  string `json:"parentId"`
	Completed bool   `json:"completed"`
}

func (todo *Taskade) Title() string {
	return "Taskade"
}

func (todo *Taskade) Setup(config *config.Config) {
	todo.apiKey = config.UString("apiKey")
	todo.baseURL = taskadeAPIURL
	todo.client = &http.Client{Timeout: 30 * time.Second}
	todo.projects = config.UList("projects")
}

func (todo *Taskade) BuildProjects() []*Project {
	projects := []*Project{}

	for _, id := range todo.projects {
		i := fmt.Sprintf("%v", id)
		proj := todo.GetProject(i)
		projects = append(projects, proj)
	}
	return projects
}

func (todo *Taskade) GetProject(id string) *Project {
	proj := &Project{
		ID:      id,
		Name:    id,
		Index:   -1,
		backend: todo,
	}

	var resp struct {
		Item struct {
			Name string `json:"name"`
		} `json:"item"`
	}
	err := todo.request(http.MethodGet, "/projects/"+url.PathEscape(id), &resp)
	if err != nil {
		proj.Err = err
		return proj
	}
	if resp.Item.Name != "" {
		proj.Name = resp.Item.Name
	}

	tasks, err := todo.LoadTasks(proj.ID)
	proj.Err = err
	proj.Tasks = tasks

	return proj
}

// LoadTasks returns the open tasks of a project. The task list of the API
// also holds the root node of the project, which has no parent, and
// completed tasks. Both are left out.
func (todo *Taskade) LoadTasks(id string) ([]Task, error) {
	var finalTasks []Task
	after := ""

	for {
		query := url.Values{}
		query.Set("limit", "1000")
		if after != "" {
			query.Set("after", after)
		}

		var page struct {
			Items      []taskadeTask `json:"items"`
			HasMore    bool          `json:"hasMore"`
			NextCursor string        `json:"nextCursor"`
		}
		path := "/projects/" + url.PathEscape(id) + "/tasks?" + query.Encode()
		if err := todo.request(http.MethodGet, path, &page); err != nil {
			return nil, err
		}

		for _, item := range page.Items {
			if item.ParentID == "" || item.Completed || strings.TrimSpace(item.Text) == "" {
				continue
			}
			finalTasks = append(finalTasks, Task{
				// The task endpoints need the project ID as well as the task ID
				ID:        id + "/" + item.ID,
				Completed: item.Completed,
				Name:      item.Text,
			})
		}

		if !page.HasMore || page.NextCursor == "" || page.NextCursor == after {
			break
		}
		after = page.NextCursor
	}

	return finalTasks, nil
}

func (todo *Taskade) CloseTask(task *Task) error {
	if task != nil {
		return todo.request(http.MethodPost, taskadeTaskPath(task.ID)+"/complete", nil)
	}
	return nil
}

func (todo *Taskade) DeleteTask(task *Task) error {
	if task != nil {
		return todo.request(http.MethodDelete, taskadeTaskPath(task.ID), nil)
	}
	return nil
}

func (todo *Taskade) Sources() []string {
	var result []string
	for _, id := range todo.projects {
		i := fmt.Sprintf("%v", id)
		result = append(result, i)
	}
	return result
}

// taskadeTaskPath turns a task ID made by LoadTasks into the API path of the task
func taskadeTaskPath(id string) string {
	projectID, taskID, _ := strings.Cut(id, "/")
	return "/projects/" + url.PathEscape(projectID) + "/tasks/" + url.PathEscape(taskID)
}

func (todo *Taskade) request(method, path string, out interface{}) error {
	req, err := http.NewRequest(method, todo.baseURL+path, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+todo.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := todo.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var apiErr struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Message != "" {
			return fmt.Errorf("taskade: %s: %s", resp.Status, apiErr.Message)
		}
		return fmt.Errorf("taskade: %s", resp.Status)
	}

	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}
