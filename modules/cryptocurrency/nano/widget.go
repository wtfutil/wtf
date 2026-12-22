package nano

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/logger"
	"github.com/wtfutil/wtf/view"
)

// rawPerXNO is the number of raw units in one XNO (10^30), the unit the node RPC returns amounts in
var rawPerXNO = new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)

var httpClient = &http.Client{Timeout: 15 * time.Second}

// Widget is the container for your module's data
type Widget struct {
	view.TextWidget
	settings *Settings
}

// NewWidget creates and returns an instance of Widget
func NewWidget(tviewApp *tview.Application, redrawChan chan bool, pages *tview.Pages, settings *Settings) *Widget {
	widget := Widget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, pages, settings.common),

		settings: settings,
	}
	return &widget
}

type accountInfo struct {
	Balance    string `json:"balance"`
	Receivable string `json:"receivable"`
	BlockCount string `json:"block_count"`
	Error      string `json:"error"`
}

/* -------------------- Exported Functions -------------------- */

// Refresh updates the onscreen contents of the widget
func (widget *Widget) Refresh() {
	// The last call should always be to the display function
	widget.display()
}

/* -------------------- Unexported Functions -------------------- */

func (widget *Widget) content() string {
	if len(widget.settings.accounts) == 0 {
		return " no accounts configured"
	}

	price, havePrice := widget.price()

	var sb strings.Builder
	for _, address := range widget.settings.accounts {
		fmt.Fprintf(&sb, "[%s]%s[white]\n", widget.settings.common.Colors.Subheading, shortAddress(address))

		info, err := widget.accountInfo(address)
		if err != nil {
			logger.Log(fmt.Sprintf("[nano] Error: account_info for %s failed. Reason: %s", address, err))
			fmt.Fprintf(&sb, " %-11s %s\n\n", "Error", err)
			continue
		}
		if info.Error == "Account not found" {
			fmt.Fprintf(&sb, " %-11s %s\n\n", "Balance", "not opened yet")
			continue
		}
		if info.Error != "" {
			fmt.Fprintf(&sb, " %-11s %s\n\n", "Error", info.Error)
			continue
		}

		fmt.Fprintf(&sb, " %-11s %s XNO\n", "Balance", rawToXNO(info.Balance, 6))
		if havePrice {
			fmt.Fprintf(&sb, " %-11s %.2f %s\n", "Value", rawToFloat(info.Balance)*price, strings.ToUpper(widget.settings.currency))
		}
		if rawToXNO(info.Receivable, 6) != "0.000000" {
			fmt.Fprintf(&sb, " %-11s %s XNO\n", "Receivable", rawToXNO(info.Receivable, 6))
		}
		fmt.Fprintf(&sb, " %-11s %s\n\n", "Blocks", info.BlockCount)
	}

	return strings.TrimRight(sb.String(), "\n")
}

// accountInfo asks the node for the balance and receivable amount of an account
func (widget *Widget) accountInfo(address string) (*accountInfo, error) {
	body, err := json.Marshal(map[string]string{
		"action":     "account_info",
		"account":    address,
		"receivable": "true",
	})
	if err != nil {
		return nil, err
	}

	resp, err := httpClient.Post(widget.settings.rpcURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("node answered %s", resp.Status)
	}

	info := accountInfo{}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

// price returns the XNO price in the configured currency, or false when it is disabled or unavailable
func (widget *Widget) price() (float64, bool) {
	currency := strings.ToLower(widget.settings.currency)
	if currency == "" {
		return 0, false
	}

	query := url.Values{"ids": {"nano"}, "vs_currencies": {currency}}
	resp, err := httpClient.Get(widget.settings.priceURL + "?" + query.Encode())
	if err != nil {
		logger.Log(fmt.Sprintf("[nano] Error: price request failed. Reason: %s", err))
		return 0, false
	}
	defer func() { _ = resp.Body.Close() }()

	parsed := map[string]map[string]float64{}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&parsed) != nil {
		return 0, false
	}
	price, ok := parsed["nano"][currency]
	return price, ok
}

// rawToXNO converts a raw amount to XNO exactly, rounded down to the given number of decimals
func rawToXNO(raw string, decimals int) string {
	value, ok := new(big.Int).SetString(raw, 10)
	if !ok || value.Sign() < 0 {
		value = big.NewInt(0)
	}

	whole, fraction := new(big.Int).QuoRem(value, rawPerXNO, new(big.Int))
	if decimals <= 0 {
		return whole.String()
	}
	digits := fmt.Sprintf("%030s", fraction.String())
	if decimals < len(digits) {
		digits = digits[:decimals]
	}
	return whole.String() + "." + digits
}

// rawToFloat converts a raw amount to XNO as a float, precise enough to show a value in fiat
func rawToFloat(raw string) float64 {
	value, ok := new(big.Float).SetString(raw)
	if !ok {
		return 0
	}
	xno, _ := new(big.Float).Quo(value, new(big.Float).SetInt(rawPerXNO)).Float64()
	return xno
}

// shortAddress keeps the start and end of an address, which is how wallets show them
func shortAddress(address string) string {
	if len(address) <= 20 {
		return address
	}
	return address[:11] + "..." + address[len(address)-6:]
}

func (widget *Widget) display() {
	widget.Redraw(func() (string, string, bool) {
		return widget.CommonSettings().Title, widget.content(), false
	})
}
