package newrelic

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/olebedev/config"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	nr "github.com/wtfutil/wtf/modules/newrelic/client"
)

const testConfig = `
applicationIDs: [1, 2]
apiKey: "secret"
position:
  top: 0
  left: 0
  height: 1
  width: 1
`

// fakeAPI answers the client's requests without a network and counts them
type fakeAPI struct {
	calls atomic.Int32
	err   error
}

func (api *fakeAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	api.calls.Add(1)

	if api.err != nil {
		return nil, api.err
	}

	bodies := map[string]string{
		"/v2/applications/1.json":             `{"application": {"id": 1, "name": "First"}}`,
		"/v2/applications/1/deployments.json": `{"deployments": [{"revision": "aaaaaaaa1"}]}`,
		"/v2/applications/2.json":             `{"application": {"id": 2, "name": "Second"}}`,
		"/v2/applications/2/deployments.json": `{"deployments": [{"revision": "bbbbbbbb2"}]}`,
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(bodies[req.URL.Path])),
		Request:    req,
	}, nil
}

func testWidget(t *testing.T, api *fakeAPI) *Widget {
	t.Helper()

	moduleConfig, err := config.ParseYaml(testConfig)
	assert.NoError(t, err)
	globalConfig, err := config.ParseYaml("wtf: {}")
	assert.NoError(t, err)

	settings := NewSettingsFromYAML("newrelic", moduleConfig, globalConfig)
	widget := NewWidget(tview.NewApplication(), make(chan bool, 1), nil, settings)

	for _, client := range widget.Clients {
		client.nrClient = nr.NewWithHTTPClient("secret", &http.Client{Transport: api})
	}

	return widget
}

func Test_content_beforeFirstRefresh(t *testing.T) {
	api := &fakeAPI{}
	widget := testWidget(t, api)

	_, content, _ := widget.content()

	assert.Contains(t, content, "Loading")
	assert.Zero(t, api.calls.Load())
}

func Test_Refresh_loadsAllApplications(t *testing.T) {
	api := &fakeAPI{}
	widget := testWidget(t, api)

	widget.Refresh()
	assert.EqualValues(t, 4, api.calls.Load())
	assert.Contains(t, widget.View.GetTitle(), "First")
	assert.Contains(t, widget.View.GetText(true), "aaaaaaaa")

	// Switching applications happens on the tview event loop, so it must not call the API
	widget.NextSource()
	assert.EqualValues(t, 4, api.calls.Load())
	assert.Contains(t, widget.View.GetTitle(), "Second")
	assert.Contains(t, widget.View.GetText(true), "bbbbbbbb")
}

func Test_Refresh_withError(t *testing.T) {
	widget := testWidget(t, &fakeAPI{err: errors.New("no connection")})

	widget.Refresh()
	title, content, wrap := widget.content()

	assert.Contains(t, title, "error")
	assert.Contains(t, content, "no connection")
	assert.True(t, wrap)
}
