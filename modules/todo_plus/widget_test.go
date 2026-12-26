package todo_plus

import (
	"testing"

	"github.com/olebedev/config"
	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/cfg"
	"github.com/wtfutil/wtf/modules/todo_plus/backend"
	"github.com/wtfutil/wtf/view"
	"gotest.tools/assert"
)

type fakeBackend struct {
	backend.Backend
	tasks  []backend.Task
	closed []string
}

func (f *fakeBackend) BuildProjects() []*backend.Project {
	return []*backend.Project{{ID: "p", Index: -1, Tasks: f.tasks}}
}

func (f *fakeBackend) Sources() []string { return []string{"p"} }

func Test_Refresh_keepsSelection(t *testing.T) {
	ymlConfig, _ := config.ParseYaml("enabled: true")
	globalConfig, _ := config.ParseYaml("wtf:\n  colors:\n    border:\n      focusable: green")
	common := cfg.NewCommonSettingsFromModule("todo_plus", "Todo", true, ymlConfig, globalConfig)

	fake := &fakeBackend{tasks: []backend.Task{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	widget := &Widget{
		MultiSourceWidget: view.NewMultiSourceWidget(common, "project", "projects"),
		ScrollableWidget:  view.NewScrollableWidget(tview.NewApplication(), make(chan bool, 10), tview.NewPages(), common),
		settings:          &Settings{Common: common},
		backend:           fake,
	}
	widget.SetRenderFunction(widget.display)

	widget.Refresh()
	widget.Next()
	widget.Next()
	widget.Refresh()

	assert.Equal(t, 1, widget.Selected)
	assert.Equal(t, 1, widget.CurrentProject().Index)

	// list got shorter while the last row was selected
	widget.Next()
	fake.tasks = fake.tasks[:2]
	widget.Refresh()

	assert.Equal(t, 1, widget.Selected)
	assert.Equal(t, 1, widget.CurrentProject().Index)
}
