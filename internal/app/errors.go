package app

import (
	"encoding/json"
	"errors"

	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/settings"
	"twentyonem/internal/modules/vault"
)

// ErrorPayload is the JSON sent to the frontend as the `cause` of a failed call.
type ErrorPayload struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

var codes = []struct {
	err  error
	code string
}{
	{vault.ErrDecrypt, "wrong_password"},
	{vault.ErrWrongPassword, "wrong_password"},
	{vault.ErrNotVault, "not_vault"},
	{vault.ErrWeakPassword, "weak_password"},
	{vault.ErrLocked, "locked"},
	{vault.ErrNotFound, "vault_not_found"},
	{vault.ErrAlreadyExists, "vault_exists"},
	{vault.ErrNewerSchema, "newer_schema"},
	{vault.ErrSamePath, "same_path"},
	{portfolio.ErrTxNotFound, "not_found"},
	{settings.ErrInvalidGoal, "validation"},
	{settings.ErrInvalidUnit, "validation"},
	{settings.ErrInvalidView, "validation"},
	{settings.ErrInvalidAPIKey, "validation"},
}

// classify maps a Go error to a stable code for the UI.
func classify(err error) ErrorPayload {
	var fe *portfolio.FieldError
	if errors.As(err, &fe) {
		return ErrorPayload{Code: "validation", Field: fe.Field, Message: fe.Msg}
	}
	var be *portfolio.BalanceError
	if errors.As(err, &be) {
		return ErrorPayload{Code: "insufficient_balance", Message: "Não é possível: " + be.Error() + "."}
	}
	for _, c := range codes {
		if errors.Is(err, c.err) {
			return ErrorPayload{Code: c.code, Message: err.Error()}
		}
	}
	return ErrorPayload{Code: "internal", Message: "Erro inesperado: " + err.Error()}
}

func marshalError(err error) []byte {
	b, _ := json.Marshal(classify(err))
	return b
}
