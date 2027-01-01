package nano

import (
	"github.com/olebedev/config"
	"github.com/wtfutil/wtf/cfg"
	"github.com/wtfutil/wtf/utils"
)

const (
	defaultFocusable = false
	defaultTitle     = "Nano"
	defaultRPCURL    = "https://rainstorm.city/api"
	defaultPriceURL  = "https://api.coingecko.com/api/v3/simple/price"
	defaultCurrency  = "usd"
)

// Settings defines the configuration properties for this module
type Settings struct {
	common *cfg.Common

	accounts []string `help:"An array of Nano (XNO) addresses to watch, e.g. nano_1abc..."`
	rpcURL   string   `help:"URL of a Nano node RPC that answers account_info. Defaults to Rainstorm City's public node." optional:"true"`
	currency string   `help:"CoinGecko currency code used to show each balance's value, or an empty string to hide it. Defaults to usd." optional:"true"`
	priceURL string   `help:"CoinGecko simple/price endpoint URL." optional:"true"`
}

// NewSettingsFromYAML creates a new settings instance from a YAML config block
func NewSettingsFromYAML(name string, ymlConfig *config.Config, globalConfig *config.Config) *Settings {
	settings := Settings{
		common: cfg.NewCommonSettingsFromModule(name, defaultTitle, defaultFocusable, ymlConfig, globalConfig),

		accounts: utils.ToStrs(ymlConfig.UList("accounts")),
		rpcURL:   ymlConfig.UString("rpcURL", defaultRPCURL),
		currency: ymlConfig.UString("currency", defaultCurrency),
		priceURL: ymlConfig.UString("priceURL", defaultPriceURL),
	}

	return &settings
}

func (widget *Widget) ConfigText() string {
	return utils.HelpFromInterface(Settings{})
}
