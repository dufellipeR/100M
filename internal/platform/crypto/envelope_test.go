package crypto

import (
	"bytes"
	"errors"
	"testing"
)

// cheap parameters so tests stay fast
var testParams = KDFParams{MemoryKiB: 64, Iterations: 1, Parallelism: 1}

func sealed(t *testing.T, pw, msg string) []byte {
	t.Helper()
	h, err := NewHeader(testParams)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Seal(h, h.DeriveKey([]byte(pw)), []byte(msg))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRoundTrip(t *testing.T) {
	data := sealed(t, "correct horse", "hello vault")
	pt, h, key, err := Open(data, []byte("correct horse"))
	if err != nil {
		t.Fatal(err)
	}
	if string(pt) != "hello vault" {
		t.Fatalf("got %q", pt)
	}
	if h.Params != testParams || len(key) != keySize {
		t.Fatalf("unexpected header/key: %+v %d", h.Params, len(key))
	}
	again, err := Seal(h, key, []byte("v2"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(again[headerSize:prefixSize], data[headerSize:prefixSize]) {
		t.Fatal("nonce reused")
	}
	if pt, err := OpenWithKey(again, key); err != nil || string(pt) != "v2" {
		t.Fatalf("reopen: %q %v", pt, err)
	}
}

func TestWrongPassword(t *testing.T) {
	data := sealed(t, "right", "secret")
	if _, _, _, err := Open(data, []byte("wrong")); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("want ErrDecrypt, got %v", err)
	}
}

func TestTamperAnyByte(t *testing.T) {
	data := sealed(t, "pw", "some payload to protect")
	for i := range data {
		mod := bytes.Clone(data)
		mod[i] ^= 0x01
		if _, _, _, err := Open(mod, []byte("pw")); err == nil {
			t.Fatalf("tampering byte %d was not detected", i)
		}
	}
}

func TestHeaderValidation(t *testing.T) {
	if _, _, _, err := Open([]byte("nope"), []byte("x")); !errors.Is(err, ErrNotVault) {
		t.Fatalf("got %v", err)
	}
	data := sealed(t, "pw", "x")
	mod := bytes.Clone(data)
	mod[4] = 99
	if _, err := ParseHeader(mod); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("got %v", err)
	}
	// absurd memory parameter must be rejected before running the KDF
	mod = bytes.Clone(data)
	copy(mod[6:10], []byte{0xff, 0xff, 0xff, 0xff})
	if _, err := ParseHeader(mod); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("got %v", err)
	}
	if _, err := ParseHeader(data[:20]); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("truncated: got %v", err)
	}
}

func TestDefaultParamsValid(t *testing.T) {
	if err := DefaultParams.validate(); err != nil {
		t.Fatal(err)
	}
}
