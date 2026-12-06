package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"twentyonem/internal/app/mcpserver"
	"twentyonem/internal/app/services"
	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/settings"
	"twentyonem/internal/modules/vault"
)

// EventPortfolioChanged tells the frontend that transactions were added
// outside the UI (by Claude, through MCP).
const EventPortfolioChanged = "portfolio:changed"

// PortfolioChanged is the payload of EventPortfolioChanged.
type PortfolioChanged struct {
	Source string                 `json:"source"` // "mcp"
	Count  int                    `json:"count"`  // transactions created
	Result portfolio.ChangeResult `json:"result"`
}

func init() {
	application.RegisterEvent[PortfolioChanged](EventPortfolioChanged)
}

// mcpControl keeps the MCP server in step with the vault and the settings:
// it runs only while the vault is unlocked and the user enabled it.
type mcpControl struct {
	srv *mcpserver.Server
	set *settings.Service
	v   *vault.Vault
}

func newMCPControl(m *Modules, addr string, emit func(PortfolioChanged)) *mcpControl {
	notify := func(c mcpserver.Change) { emit(PortfolioChanged{Source: "mcp", Count: c.Count, Result: c.Result}) }
	return &mcpControl{
		srv: mcpserver.New(addr, m.Portfolio, m.Pricing, notify),
		set: m.Settings,
		v:   m.Vault,
	}
}

// Sync starts, stops or re-keys the server. Start errors (port in use) are
// kept in the server status for the settings screen.
func (c *mcpControl) Sync() {
	st, err := c.set.Get()
	if err != nil || !c.v.IsUnlocked() || !st.MCPEnabled {
		c.srv.Stop()
		return
	}
	_ = c.srv.Start(st.MCPToken)
}

// Status reports the server state plus the command to register it in Claude
// Code ("" while disabled or locked).
func (c *mcpControl) Status() services.MCPStatus {
	ss := c.srv.Status()
	out := services.MCPStatus{Running: ss.Running, URL: ss.URL, Error: ss.Error}
	if st, err := c.set.Get(); err == nil {
		out.Enabled = st.MCPEnabled
		if st.MCPEnabled && st.MCPToken != "" {
			out.Command = "claude mcp add --transport http --scope user 21m " + ss.URL +
				` --header "Authorization: Bearer ` + st.MCPToken + `"`
		}
	}
	return out
}
