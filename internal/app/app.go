// Package app is the composition root: it wires modules together and
// registers the Wails services exposed to the frontend.
package app

import (
	"io/fs"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"twentyonem/internal/app/mcpserver"
	"twentyonem/internal/app/services"
	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/modules/pricing/coingecko"
	"twentyonem/internal/modules/settings"
	"twentyonem/internal/modules/vault"
	"twentyonem/internal/platform/httpx"
)

// Version is the app version (overridable with -ldflags "-X").
var Version = "0.3.0"

// LinuxAppID is the GTK application id / Wayland app_id.
const LinuxAppID = "app.twentyonem"

// Modules groups the wired module services (useful for tests).
type Modules struct {
	Vault     *vault.Vault
	Settings  *settings.Service
	Pricing   *pricing.Service
	Portfolio *portfolio.Service
}

// Wire builds every module and connects their ports.
func Wire(v *vault.Vault, provider pricing.Provider) *Modules {
	set := settings.New(vault.NewSection[settings.Settings](v, "settings"))
	if provider == nil {
		provider = coingecko.New(httpx.New("21M-desktop/"+Version), set.APIKey)
	}
	pr := pricing.New(provider, vault.NewSection[pricing.State](v, "pricing"))
	pf := portfolio.New(
		vault.NewSection[portfolio.State](v, "portfolio"),
		pr,
		set,
		priceAdapter{pr},
	)
	return &Modules{Vault: v, Settings: set, Pricing: pr, Portfolio: pf}
}

// priceAdapter exposes the pricing snapshot as a portfolio.PriceSource.
type priceAdapter struct{ p *pricing.Service }

func (a priceAdapter) Latest() (*portfolio.Quote, error) {
	s, err := a.p.Latest()
	if err != nil || s == nil {
		return nil, err
	}
	return &portfolio.Quote{BTCBRL: s.BTCBRL, BTCUSD: s.BTCUSD, FetchedAt: s.FetchedAt}, nil
}

// App wraps the Wails application.
type App struct {
	wails *application.App
}

// New builds the application with all modules wired.
func New(assets fs.FS) (*App, error) {
	// TWENTYONEM_VAULT overrides the vault location (development/testing).
	v, err := vault.New(vault.Options{Path: os.Getenv("TWENTYONEM_VAULT")})
	if err != nil {
		return nil, err
	}
	m := Wire(v, nil)
	mc := newMCPControl(m, mcpserver.DefaultAddr, func(ev PortfolioChanged) {
		application.Get().Event.Emit(EventPortfolioChanged, ev)
	})

	wa := application.New(application.Options{
		Name:        "21M",
		Description: "Sua jornada rumo a 1 bitcoin",
		Services: []application.Service{
			application.NewService(&services.VaultService{V: m.Vault, OnChange: mc.Sync}),
			application.NewService(&services.PortfolioService{P: m.Portfolio}),
			application.NewService(&services.PricingService{P: m.Pricing}),
			application.NewService(&services.SettingsService{S: m.Settings, P: m.Portfolio, MCP: mc}),
		},
		MarshalError: marshalError,
		// On Wayland the window's app_id comes from these; GNOME matches it to
		// StartupWMClass in the installed twentyonem.desktop to show the icon
		// in the dock. Keep LinuxAppID in sync with build/linux/Taskfile.yml.
		Linux: application.LinuxOptions{ApplicationID: LinuxAppID, ProgramName: LinuxAppID},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	wa.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "21M",
		Width:            1280,
		Height:           840,
		MinWidth:         1000,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(11, 11, 15),
		URL:              "/",
	})

	return &App{wails: wa}, nil
}

// Run blocks until the application exits.
func (a *App) Run() error { return a.wails.Run() }
