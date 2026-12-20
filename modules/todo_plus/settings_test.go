package todo_plus

import (
	"testing"

	"github.com/olebedev/config"
	"github.com/stretchr/testify/assert"
)

func TestFromTaskade(t *testing.T) {
	globalConfig, err := config.ParseYaml("wtf: {}")
	assert.NoError(t, err)

	t.Run("reads the token and projects from the config", func(t *testing.T) {
		t.Setenv("WTF_TASKADE_TOKEN", "")
		ymlConfig, err := config.ParseYaml("apiKey: abc\nprojects:\n  - p1\n  - p2\n")
		assert.NoError(t, err)

		settings := FromTaskade("taskade", ymlConfig, globalConfig)

		assert.Equal(t, "taskade", settings.backendType)
		assert.Equal(t, "abc", settings.backendSettings.UString("apiKey"))
		assert.Equal(t, []interface{}{"p1", "p2"}, settings.backendSettings.UList("projects"))
	})

	t.Run("falls back to the WTF_TASKADE_TOKEN environment variable", func(t *testing.T) {
		t.Setenv("WTF_TASKADE_TOKEN", "from-env")
		ymlConfig, err := config.ParseYaml("projects:\n  - p1\n")
		assert.NoError(t, err)

		settings := FromTaskade("taskade", ymlConfig, globalConfig)

		assert.Equal(t, "from-env", settings.backendSettings.UString("apiKey"))
	})
}
