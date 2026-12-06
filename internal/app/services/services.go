// Package services holds the thin Wails-bound facades. They translate between
// the frontend and the modules and contain no business rules.
package services

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/modules/settings"
	"twentyonem/internal/modules/vault"
)

const vaultFilter = "*.21m"

// --- Vault ----------------------------------------------------------------

// VaultService exposes vault lifecycle, export and import. OnChange, when
// set, runs after the vault opens or closes (it keeps the MCP server in step).
type VaultService struct {
	V        *vault.Vault
	OnChange func()
}

func (s *VaultService) changed(err error) error {
	if err == nil && s.OnChange != nil {
		s.OnChange()
	}
	return err
}

// Exists reports whether a vault was already created on this machine.
func (s *VaultService) Exists() bool { return s.V.Exists() }

// IsUnlocked reports whether the vault is open.
func (s *VaultService) IsUnlocked() bool { return s.V.IsUnlocked() }

// Create makes a new vault protected by password.
func (s *VaultService) Create(password string) error { return s.changed(s.V.Create(password)) }

// Unlock opens the vault.
func (s *VaultService) Unlock(password string) error { return s.changed(s.V.Unlock(password)) }

// Lock closes the vault and wipes the key from memory.
func (s *VaultService) Lock() {
	s.V.Lock()
	_ = s.changed(nil)
}

// ChangePassword re-encrypts the vault with a new password.
func (s *VaultService) ChangePassword(oldPassword, newPassword string) error {
	return s.V.ChangePassword(oldPassword, newPassword)
}

// Export asks where to save a copy of the encrypted vault. It returns the
// chosen path, or "" if the user cancelled.
func (s *VaultService) Export() (string, error) {
	path, err := application.Get().Dialog.SaveFile().
		SetFilename("21m-backup.21m").
		AddFilter("Cofre 21M", vaultFilter).
		CanCreateDirectories(true).
		SetButtonText("Exportar").
		PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	return path, s.V.ExportTo(path)
}

// ChooseImportFile asks for a vault file to import. Returns "" if cancelled.
func (s *VaultService) ChooseImportFile() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Importar cofre 21M").
		AddFilter("Cofre 21M", vaultFilter).
		CanChooseFiles(true).
		PromptForSingleSelection()
}

// Import replaces the current vault with path, which must open with password.
func (s *VaultService) Import(path, password string) error {
	return s.changed(s.V.ImportFrom(path, password))
}

// ServiceShutdown wipes the key when the app exits.
func (s *VaultService) ServiceShutdown() error {
	s.V.Lock()
	_ = s.changed(nil)
	return nil
}

// --- Portfolio ------------------------------------------------------------

// PortfolioService exposes contributions and dashboard numbers.
type PortfolioService struct{ P *portfolio.Service }

func (s *PortfolioService) List() ([]portfolio.Transaction, error) { return s.P.List() }

func (s *PortfolioService) Add(ctx context.Context, in portfolio.TxInput) (portfolio.ChangeResult, error) {
	return s.P.Add(ctx, in)
}

func (s *PortfolioService) Update(ctx context.Context, id string, in portfolio.TxInput) (portfolio.ChangeResult, error) {
	return s.P.Update(ctx, id, in)
}

func (s *PortfolioService) Delete(id string) (portfolio.Summary, error) { return s.P.Delete(id) }

func (s *PortfolioService) Summary() (portfolio.Summary, error) { return s.P.Summary() }

func (s *PortfolioService) Timeline() ([]portfolio.Point, error) { return s.P.Timeline() }

// --- Pricing --------------------------------------------------------------

// PricingService exposes the refresh button and the source health badge.
type PricingService struct{ P *pricing.Service }

func (s *PricingService) Refresh(ctx context.Context) (pricing.Status, error) {
	return s.P.Refresh(ctx)
}

func (s *PricingService) Status() (pricing.Status, error) { return s.P.Status() }

// --- Settings -------------------------------------------------------------

// MCPStatus is the state of the local MCP server shown in the settings.
type MCPStatus struct {
	Enabled bool   `json:"enabled"`
	Running bool   `json:"running"`
	URL     string `json:"url"`
	Error   string `json:"error"`   // e.g. port in use
	Command string `json:"command"` // `claude mcp add …`, "" while disabled
}

// MCPControl keeps the MCP server in step with the settings.
type MCPControl interface {
	Sync()
	Status() MCPStatus
}

// SettingsService exposes user preferences.
type SettingsService struct {
	S   *settings.Service
	P   *portfolio.Service
	MCP MCPControl
}

func (s *SettingsService) Get() (settings.Settings, error) { return s.S.Get() }

// SetGoal sets the goal in BTC and silently marks milestones already reached
// under the new goal as celebrated.
func (s *SettingsService) SetGoal(btc string) (settings.Settings, error) {
	st, err := s.S.SetGoalBTC(btc)
	if err != nil {
		return st, err
	}
	return st, s.P.ResetMilestones()
}

func (s *SettingsService) SetInputUnit(u string) (settings.Settings, error) {
	return s.S.SetInputUnit(u)
}

func (s *SettingsService) SetProgressView(v string) (settings.Settings, error) {
	return s.S.SetProgressView(v)
}

func (s *SettingsService) SetAPIKey(k string) (settings.Settings, error) { return s.S.SetAPIKey(k) }

// MCPStatus reports the local MCP server state.
func (s *SettingsService) MCPStatus() MCPStatus { return s.MCP.Status() }

// SetMCPEnabled turns the MCP integration on or off.
func (s *SettingsService) SetMCPEnabled(on bool) (MCPStatus, error) {
	if _, err := s.S.SetMCPEnabled(on); err != nil {
		return MCPStatus{}, err
	}
	s.MCP.Sync()
	return s.MCP.Status(), nil
}

// RotateMCPToken issues a new MCP token; the old one stops working at once.
func (s *SettingsService) RotateMCPToken() (MCPStatus, error) {
	if _, err := s.S.RotateMCPToken(); err != nil {
		return MCPStatus{}, err
	}
	s.MCP.Sync()
	return s.MCP.Status(), nil
}
