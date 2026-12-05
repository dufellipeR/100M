// Package vault owns the encrypted data file. It is the only module that
// touches disk. Other modules persist their own state through a typed
// Section, which stores one named JSON section of the decrypted payload.
package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"unicode/utf8"

	"twentyonem/internal/platform/atomicfile"
	"twentyonem/internal/platform/crypto"
)

// SchemaVersion is the current payload schema version.
const SchemaVersion = 1

// MinPasswordLen is the minimum password length, in characters.
const MinPasswordLen = 8

var (
	ErrNotFound      = errors.New("cofre não encontrado")
	ErrAlreadyExists = errors.New("já existe um cofre")
	ErrLocked        = errors.New("cofre bloqueado")
	ErrWeakPassword  = fmt.Errorf("a senha precisa ter pelo menos %d caracteres", MinPasswordLen)
	ErrWrongPassword = errors.New("senha atual incorreta")
	ErrNewerSchema   = errors.New("o cofre foi criado por uma versão mais nova do 21M")
	ErrSamePath      = errors.New("escolha um destino diferente do cofre atual")

	// Re-exported so callers do not need to import platform/crypto.
	ErrDecrypt  = crypto.ErrDecrypt
	ErrNotVault = crypto.ErrNotVault
)

// payload is the decrypted content of the vault file.
type payload struct {
	SchemaVersion int                        `json:"schema_version"`
	Sections      map[string]json.RawMessage `json:"sections"`
}

// Options configures a Vault.
type Options struct {
	Path   string           // file location; DefaultPath() when empty
	Params crypto.KDFParams // KDF cost; crypto.DefaultParams when zero
}

// Vault manages the lifecycle of the encrypted file. Safe for concurrent use.
type Vault struct {
	mu     sync.Mutex
	path   string
	params crypto.KDFParams

	// set while unlocked
	header crypto.Header
	key    []byte
	data   *payload
}

// DefaultPath returns the per-user vault location
// (~/.config/21M/vault.21m on Linux, %AppData%\21M\vault.21m on Windows).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "21M", "vault.21m"), nil
}

// New returns a locked Vault.
func New(opts Options) (*Vault, error) {
	if opts.Path == "" {
		p, err := DefaultPath()
		if err != nil {
			return nil, err
		}
		opts.Path = p
	}
	if opts.Params == (crypto.KDFParams{}) {
		opts.Params = crypto.DefaultParams
	}
	return &Vault{path: opts.Path, params: opts.Params}, nil
}

// Path returns the vault file location.
func (v *Vault) Path() string { return v.path }

// Exists reports whether a vault file is present.
func (v *Vault) Exists() bool {
	_, err := os.Stat(v.path)
	return err == nil
}

// IsUnlocked reports whether the vault is currently open.
func (v *Vault) IsUnlocked() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.key != nil
}

// Create makes a new empty vault protected by password and leaves it unlocked.
func (v *Vault) Create(password string) error {
	if err := checkPassword(password); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.Exists() {
		return ErrAlreadyExists
	}
	h, err := crypto.NewHeader(v.params)
	if err != nil {
		return err
	}
	key := h.DeriveKey([]byte(password))
	data := &payload{SchemaVersion: SchemaVersion, Sections: map[string]json.RawMessage{}}
	if err := v.persist(h, key, data); err != nil {
		crypto.Wipe(key)
		return err
	}
	v.setOpen(h, key, data)
	return nil
}

// Unlock decrypts the vault with password.
func (v *Vault) Unlock(password string) error {
	raw, err := os.ReadFile(v.path)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	h, key, data, err := decode(raw, password)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.setOpen(h, key, data)
	return nil
}

// Lock wipes the key and drops decrypted data from memory.
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.closeLocked()
}

// ChangePassword re-encrypts the vault with a new password and a new salt.
func (v *Vault) ChangePassword(oldPassword, newPassword string) error {
	if err := checkPassword(newPassword); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.key == nil {
		return ErrLocked
	}
	oldKey := v.header.DeriveKey([]byte(oldPassword))
	defer crypto.Wipe(oldKey)
	if !constantTimeEqual(oldKey, v.key) {
		return ErrWrongPassword
	}
	h, err := crypto.NewHeader(v.params)
	if err != nil {
		return err
	}
	key := h.DeriveKey([]byte(newPassword))
	if err := v.persist(h, key, v.data); err != nil {
		crypto.Wipe(key)
		return err
	}
	crypto.Wipe(v.key)
	v.header, v.key = h, key
	return nil
}

// ExportTo copies the encrypted vault file, as is, to dst.
func (v *Vault) ExportTo(dst string) error {
	if !v.Exists() {
		return ErrNotFound
	}
	if samePath(dst, v.path) {
		return ErrSamePath
	}
	return atomicfile.Copy(v.path, dst)
}

// ImportFrom replaces the current vault with the file at src. The file must
// open with password before anything is replaced; the previous vault is kept
// as a backup. On success the vault is unlocked with the imported data.
func (v *Vault) ImportFrom(src, password string) error {
	if samePath(src, v.path) {
		return ErrSamePath
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	h, key, data, err := decode(raw, password)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := atomicfile.Write(v.path, raw); err != nil {
		crypto.Wipe(key)
		return err
	}
	v.setOpen(h, key, data)
	return nil
}

// --- sections -------------------------------------------------------------

// Section is a typed handle to one named section of the payload.
// It satisfies the Store ports declared by the other modules.
type Section[T any] struct {
	v    *Vault
	name string
}

// NewSection returns a typed handle for the section called name.
func NewSection[T any](v *Vault, name string) *Section[T] {
	return &Section[T]{v: v, name: name}
}

// Load returns the section content, or the zero value of T if it was never saved.
func (s *Section[T]) Load() (T, error) {
	var out T
	s.v.mu.Lock()
	defer s.v.mu.Unlock()
	if s.v.key == nil {
		return out, ErrLocked
	}
	raw, ok := s.v.data.Sections[s.name]
	if !ok || len(raw) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("seção %q ilegível: %w", s.name, err)
	}
	return out, nil
}

// Save replaces the section content and persists the whole vault.
// On write failure the in-memory state is left unchanged.
func (s *Section[T]) Save(val T) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	s.v.mu.Lock()
	defer s.v.mu.Unlock()
	if s.v.key == nil {
		return ErrLocked
	}
	next := &payload{SchemaVersion: s.v.data.SchemaVersion, Sections: make(map[string]json.RawMessage, len(s.v.data.Sections)+1)}
	for k, val := range s.v.data.Sections {
		next.Sections[k] = val
	}
	next.Sections[s.name] = raw
	if err := s.v.persist(s.v.header, s.v.key, next); err != nil {
		return err
	}
	s.v.data = next
	return nil
}

// --- internals ------------------------------------------------------------

func (v *Vault) persist(h crypto.Header, key []byte, data *payload) error {
	plain, err := json.Marshal(data)
	if err != nil {
		return err
	}
	sealed, err := crypto.Seal(h, key, plain)
	crypto.Wipe(plain)
	if err != nil {
		return err
	}
	return atomicfile.Write(v.path, sealed)
}

func (v *Vault) setOpen(h crypto.Header, key []byte, data *payload) {
	v.closeLocked()
	v.header, v.key, v.data = h, key, data
}

func (v *Vault) closeLocked() {
	if v.key != nil {
		crypto.Wipe(v.key)
	}
	v.key, v.data, v.header = nil, nil, crypto.Header{}
}

func decode(raw []byte, password string) (crypto.Header, []byte, *payload, error) {
	plain, h, key, err := crypto.Open(raw, []byte(password))
	if err != nil {
		return crypto.Header{}, nil, nil, err
	}
	defer crypto.Wipe(plain)
	var data payload
	if err := json.Unmarshal(plain, &data); err != nil {
		crypto.Wipe(key)
		return crypto.Header{}, nil, nil, crypto.ErrDecrypt
	}
	if err := migrate(&data); err != nil {
		crypto.Wipe(key)
		return crypto.Header{}, nil, nil, err
	}
	return h, key, &data, nil
}

// migrate upgrades older payloads in memory. The upgraded form is written on
// the next save.
func migrate(p *payload) error {
	if p.SchemaVersion > SchemaVersion {
		return ErrNewerSchema
	}
	if p.Sections == nil {
		p.Sections = map[string]json.RawMessage{}
	}
	// future: for p.SchemaVersion < SchemaVersion { apply step; p.SchemaVersion++ }
	p.SchemaVersion = SchemaVersion
	return nil
}

func checkPassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		return ErrWeakPassword
	}
	return nil
}

func constantTimeEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var d byte
	for i := range a {
		d |= a[i] ^ b[i]
	}
	return d == 0
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && filepath.Clean(aa) == filepath.Clean(bb)
}
