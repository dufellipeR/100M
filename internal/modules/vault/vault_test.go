package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"twentyonem/internal/platform/atomicfile"
	"twentyonem/internal/platform/crypto"
)

var fast = crypto.KDFParams{MemoryKiB: 64, Iterations: 1, Parallelism: 1}

type demo struct {
	Items []string `json:"items"`
}

func newVault(t *testing.T) *Vault {
	t.Helper()
	v, err := New(Options{Path: filepath.Join(t.TempDir(), "21M", "vault.21m"), Params: fast})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLifecycle(t *testing.T) {
	v := newVault(t)
	if v.Exists() {
		t.Fatal("should not exist yet")
	}
	if err := v.Unlock("whatever1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := v.Create("short"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("got %v", err)
	}
	if err := v.Create("senha-forte"); err != nil {
		t.Fatal(err)
	}
	if err := v.Create("senha-forte"); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("got %v", err)
	}

	sec := NewSection[demo](v, "demo")
	got, err := sec.Load()
	if err != nil || got.Items != nil {
		t.Fatalf("empty section: %+v %v", got, err)
	}
	if err := sec.Save(demo{Items: []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}

	// plaintext must never hit disk
	raw, _ := os.ReadFile(v.Path())
	if bytes.Contains(raw, []byte("items")) {
		t.Fatal("plaintext found in vault file")
	}

	v.Lock()
	if _, err := sec.Load(); !errors.Is(err, ErrLocked) {
		t.Fatalf("got %v", err)
	}
	if err := v.Unlock("errada-123"); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("got %v", err)
	}
	if err := v.Unlock("senha-forte"); err != nil {
		t.Fatal(err)
	}
	got, _ = sec.Load()
	if len(got.Items) != 2 || got.Items[1] != "b" {
		t.Fatalf("got %+v", got)
	}
}

func TestChangePassword(t *testing.T) {
	v := newVault(t)
	must(t, v.Create("primeira-senha"))
	must(t, NewSection[demo](v, "demo").Save(demo{Items: []string{"x"}}))

	if err := v.ChangePassword("nao-e-essa", "segunda-senha"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("got %v", err)
	}
	must(t, v.ChangePassword("primeira-senha", "segunda-senha"))
	v.Lock()
	if err := v.Unlock("primeira-senha"); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("old password still works: %v", err)
	}
	must(t, v.Unlock("segunda-senha"))
	got, _ := NewSection[demo](v, "demo").Load()
	if len(got.Items) != 1 {
		t.Fatalf("data lost after password change: %+v", got)
	}
}

func TestExportImport(t *testing.T) {
	src := newVault(t)
	must(t, src.Create("senha-origem"))
	must(t, NewSection[demo](src, "demo").Save(demo{Items: []string{"from-src"}}))
	exported := filepath.Join(t.TempDir(), "backup.21m")
	must(t, src.ExportTo(exported))
	if err := src.ExportTo(src.Path()); !errors.Is(err, ErrSamePath) {
		t.Fatalf("got %v", err)
	}

	dst := newVault(t)
	must(t, dst.Create("senha-destino"))
	must(t, NewSection[demo](dst, "demo").Save(demo{Items: []string{"old"}}))

	// wrong password: nothing is replaced
	if err := dst.ImportFrom(exported, "senha-destino"); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("got %v", err)
	}
	got, _ := NewSection[demo](dst, "demo").Load()
	if got.Items[0] != "old" {
		t.Fatal("vault replaced despite failed import")
	}

	must(t, dst.ImportFrom(exported, "senha-origem"))
	got, _ = NewSection[demo](dst, "demo").Load()
	if got.Items[0] != "from-src" {
		t.Fatalf("got %+v", got)
	}
	// previous vault kept as backup and still opens with its own password
	bak, err := os.ReadFile(atomicfile.BackupPath(dst.Path()))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := crypto.Open(bak, []byte("senha-destino")); err != nil {
		t.Fatalf("backup does not open: %v", err)
	}
	// imported vault now uses the source password
	dst.Lock()
	must(t, dst.Unlock("senha-origem"))
}

func TestImportGarbage(t *testing.T) {
	v := newVault(t)
	p := filepath.Join(t.TempDir(), "x.21m")
	must(t, os.WriteFile(p, []byte("not a vault"), 0o600))
	if err := v.ImportFrom(p, "qualquer-senha"); !errors.Is(err, ErrNotVault) {
		t.Fatalf("got %v", err)
	}
	if v.Exists() {
		t.Fatal("garbage import created a vault")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
