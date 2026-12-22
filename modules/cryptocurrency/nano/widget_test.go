package nano

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/olebedev/config"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
)

const (
	opened   = "nano_1nanode8ngaakzbck8smq6ru9bethqwyehomf79sae1k7xd47dkidjqzffeg"
	unopened = "nano_1111111111111111111111111111111111111111111111111111hifc8npp"
)

func TestRawToXNO(t *testing.T) {
	assert.Equal(t, "0.437022", rawToXNO("437022401290003970326450322946", 6))
	assert.Equal(t, "2309.418301", rawToXNO("2309418301431779301202604311183361", 6))
	assert.Equal(t, "1.00", rawToXNO("1000000000000000000000000000000", 2))
	assert.Equal(t, "0.000000", rawToXNO("1", 6))
	assert.Equal(t, "1", rawToXNO("1388600000000000000000000000000", 0))
	assert.Equal(t, "0.000000", rawToXNO("", 6))
	assert.Equal(t, "0.000000", rawToXNO("not-a-number", 6))
}

func TestShortAddress(t *testing.T) {
	assert.Equal(t, "nano_1nanod...qzffeg", shortAddress(opened))
	assert.Equal(t, "short", shortAddress("short"))
}

// fakeNode answers account_info the way a Nano node does (responses trimmed from node.somenano.com)
func fakeNode(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		raw, _ := io.ReadAll(r.Body)
		req := map[string]string{}
		assert.NoError(t, json.Unmarshal(raw, &req))
		assert.Equal(t, "account_info", req["action"])
		assert.Equal(t, "true", req["receivable"])

		switch req["account"] {
		case opened:
			_, _ = io.WriteString(w, `{"balance":"437022401290003970326450322946","block_count":"52","receivable":"2309418301431779301202604311183361"}`)
		case unopened:
			_, _ = io.WriteString(w, `{"error":"Account not found"}`)
		default:
			_, _ = io.WriteString(w, `{"error":"Bad account number"}`)
		}
	}))
}

func fakePrice(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "nano", r.URL.Query().Get("ids"))
		assert.Equal(t, "eur", r.URL.Query().Get("vs_currencies"))
		_, _ = io.WriteString(w, `{"nano":{"eur":0.5}}`)
	}))
}

func newTestWidget(t *testing.T, yml string) *Widget {
	ymlConfig, err := config.ParseYaml(yml)
	assert.NoError(t, err)
	globalConfig, err := config.ParseYaml("wtf: {}")
	assert.NoError(t, err)
	settings := NewSettingsFromYAML("nano", ymlConfig, globalConfig)
	return NewWidget(tview.NewApplication(), make(chan bool, 1), tview.NewPages(), settings)
}

func TestDefaults(t *testing.T) {
	widget := newTestWidget(t, `accounts: ["`+opened+`"]`)
	assert.Equal(t, "Nano", widget.CommonSettings().Title)
	assert.Equal(t, "https://node.somenano.com/proxy", widget.settings.rpcURL)
	assert.Equal(t, "usd", widget.settings.currency)
	assert.Equal(t, []string{opened}, widget.settings.accounts)
}

func TestContent(t *testing.T) {
	node := fakeNode(t)
	defer node.Close()
	prices := fakePrice(t)
	defer prices.Close()

	widget := newTestWidget(t, `
rpcURL: "`+node.URL+`"
priceURL: "`+prices.URL+`"
currency: eur
accounts:
  - "`+opened+`"
  - "`+unopened+`"
  - "nano_bad"
`)
	out := widget.content()

	assert.Contains(t, out, "nano_1nanod...qzffeg")
	assert.Contains(t, out, "Balance     0.437022 XNO")
	assert.Contains(t, out, "Value       0.22 EUR")
	assert.Contains(t, out, "Receivable  2309.418301 XNO")
	assert.Contains(t, out, "Blocks      52")
	assert.Contains(t, out, "not opened yet")
	assert.Contains(t, out, "Bad account number")
}

func TestContentWithoutPrice(t *testing.T) {
	node := fakeNode(t)
	defer node.Close()

	widget := newTestWidget(t, `
rpcURL: "`+node.URL+`"
priceURL: "http://127.0.0.1:1/unused"
currency: ""
accounts: ["`+opened+`"]
`)
	out := widget.content()

	assert.Contains(t, out, "Balance     0.437022 XNO")
	assert.NotContains(t, out, "Value")
}

func TestContentWithoutAccounts(t *testing.T) {
	assert.Contains(t, newTestWidget(t, `title: "Nano"`).content(), "no accounts configured")
}
