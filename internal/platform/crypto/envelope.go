// Package crypto implements the password-based encrypted envelope used by the
// vault file: Argon2id key derivation + XChaCha20-Poly1305 AEAD.
//
// Layout (little endian):
//
//	offset size field
//	0      4    magic "21MV"
//	4      1    format version (1)
//	5      1    kdf id (1 = argon2id)
//	6      4    argon2 memory in KiB
//	10     4    argon2 iterations
//	14     1    argon2 parallelism
//	15     16   salt
//	31     24   nonce
//	55     ...  ciphertext + 16-byte tag
//
// Bytes [0:55] are authenticated as associated data, so tampering with any
// header field (including KDF parameters) makes decryption fail.
package crypto

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

const (
	magic         = "21MV"
	formatVersion = 1
	kdfArgon2id   = 1

	saltSize   = 16
	keySize    = chacha20poly1305.KeySize
	nonceSize  = chacha20poly1305.NonceSizeX
	headerSize = 4 + 1 + 1 + 4 + 4 + 1 + saltSize // 31
	prefixSize = headerSize + nonceSize           // 55
)

var (
	// ErrNotVault means the data does not look like a 21M vault at all.
	ErrNotVault = errors.New("arquivo não é um cofre 21M")
	// ErrUnsupported means the vault was written by an incompatible version.
	ErrUnsupported = errors.New("versão do cofre não suportada")
	// ErrDecrypt covers both a wrong password and a corrupted/tampered file.
	// They are intentionally indistinguishable.
	ErrDecrypt = errors.New("senha incorreta ou arquivo corrompido")
)

// KDFParams are the Argon2id cost parameters stored in the header.
type KDFParams struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
}

// DefaultParams is the production cost: 64 MiB, 3 passes, 4 lanes.
var DefaultParams = KDFParams{MemoryKiB: 64 * 1024, Iterations: 3, Parallelism: 4}

// Bounds accepted when reading a header, so a crafted file cannot make the
// app allocate absurd amounts of memory or spin forever.
const (
	maxMemoryKiB  = 1024 * 1024 // 1 GiB
	maxIterations = 20
	maxLanes      = 16
)

func (p KDFParams) validate() error {
	if p.Parallelism < 1 || p.Parallelism > maxLanes ||
		p.Iterations < 1 || p.Iterations > maxIterations ||
		p.MemoryKiB < 8*uint32(p.Parallelism) || p.MemoryKiB > maxMemoryKiB {
		return fmt.Errorf("%w: parâmetros de KDF inválidos", ErrUnsupported)
	}
	return nil
}

// Header identifies the KDF parameters and salt used to derive the key.
type Header struct {
	Params KDFParams
	Salt   [saltSize]byte
}

// NewHeader returns a header with the given parameters and a fresh random salt.
func NewHeader(p KDFParams) (Header, error) {
	if err := p.validate(); err != nil {
		return Header{}, err
	}
	h := Header{Params: p}
	if _, err := rand.Read(h.Salt[:]); err != nil {
		return Header{}, err
	}
	return h, nil
}

// DeriveKey derives the 32-byte encryption key from a password.
func (h Header) DeriveKey(password []byte) []byte {
	return argon2.IDKey(password, h.Salt[:], h.Params.Iterations, h.Params.MemoryKiB, h.Params.Parallelism, keySize)
}

func (h Header) marshal() []byte {
	b := make([]byte, headerSize)
	copy(b[0:4], magic)
	b[4] = formatVersion
	b[5] = kdfArgon2id
	binary.LittleEndian.PutUint32(b[6:10], h.Params.MemoryKiB)
	binary.LittleEndian.PutUint32(b[10:14], h.Params.Iterations)
	b[14] = h.Params.Parallelism
	copy(b[15:31], h.Salt[:])
	return b
}

// ParseHeader reads and validates the header of an envelope.
func ParseHeader(data []byte) (Header, error) {
	if len(data) < 4 || string(data[0:4]) != magic {
		return Header{}, ErrNotVault
	}
	if len(data) < prefixSize+chacha20poly1305.Overhead {
		return Header{}, ErrDecrypt
	}
	if data[4] != formatVersion || data[5] != kdfArgon2id {
		return Header{}, ErrUnsupported
	}
	var h Header
	h.Params.MemoryKiB = binary.LittleEndian.Uint32(data[6:10])
	h.Params.Iterations = binary.LittleEndian.Uint32(data[10:14])
	h.Params.Parallelism = data[14]
	copy(h.Salt[:], data[15:31])
	if err := h.Params.validate(); err != nil {
		return Header{}, err
	}
	return h, nil
}

// Seal encrypts plaintext with key under header h, using a fresh random nonce.
func Seal(h Header, key, plaintext []byte) ([]byte, error) {
	if len(key) != keySize {
		return nil, errors.New("tamanho de chave inválido")
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, prefixSize, prefixSize+len(plaintext)+aead.Overhead())
	copy(out, h.marshal())
	if _, err := rand.Read(out[headerSize:prefixSize]); err != nil {
		return nil, err
	}
	return aead.Seal(out, out[headerSize:prefixSize], plaintext, out[:prefixSize]), nil
}

// OpenWithKey decrypts an envelope with an already derived key.
func OpenWithKey(data, key []byte) ([]byte, error) {
	if _, err := ParseHeader(data); err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, ErrDecrypt
	}
	pt, err := aead.Open(nil, data[headerSize:prefixSize], data[prefixSize:], data[:prefixSize])
	if err != nil {
		return nil, ErrDecrypt
	}
	return pt, nil
}

// Open decrypts an envelope with a password. It returns the plaintext together
// with the header and derived key, so the caller can re-seal later without
// running the KDF again.
func Open(data, password []byte) (plaintext []byte, h Header, key []byte, err error) {
	h, err = ParseHeader(data)
	if err != nil {
		return nil, Header{}, nil, err
	}
	key = h.DeriveKey(password)
	plaintext, err = OpenWithKey(data, key)
	if err != nil {
		Wipe(key)
		return nil, Header{}, nil, err
	}
	return plaintext, h, key, nil
}

// Wipe overwrites b with zeros (best effort; Go may have copied it elsewhere).
func Wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
