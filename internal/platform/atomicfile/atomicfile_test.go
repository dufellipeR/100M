package atomicfile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteAndBackup(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "21M")
	p := filepath.Join(dir, "vault.21m")

	if err := Write(p, []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(BackupPath(p)); !os.IsNotExist(err) {
		t.Fatalf("no backup expected on first write, got %v", err)
	}
	if err := Write(p, []byte("v2")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "v2" {
		t.Fatalf("current = %q", b)
	}
	if b, _ := os.ReadFile(BackupPath(p)); string(b) != "v1" {
		t.Fatalf("backup = %q", b)
	}
	if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}

	if runtime.GOOS != "windows" {
		st, _ := os.Stat(p)
		if st.Mode().Perm() != FilePerm {
			t.Errorf("file perm = %v", st.Mode().Perm())
		}
		dst, _ := os.Stat(dir)
		if dst.Mode().Perm() != DirPerm {
			t.Errorf("dir perm = %v", dst.Mode().Perm())
		}
	}
}

func TestCopy(t *testing.T) {
	d := t.TempDir()
	src, dst := filepath.Join(d, "a"), filepath.Join(d, "out", "b")
	if err := os.WriteFile(src, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Copy(src, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "data" {
		t.Fatalf("got %q", b)
	}
}
