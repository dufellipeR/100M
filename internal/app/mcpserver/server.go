// Package mcpserver exposes the portfolio to Claude Code through a local MCP
// server (Streamable HTTP on loopback). Like internal/app/services it is a
// thin layer: it translates tool arguments to module calls and holds no
// business rules. It runs inside the app process because only the app holds
// the vault key and the decrypted payload.
package mcpserver

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/pricing"
)

// DefaultAddr is the fixed loopback address, so the `claude mcp add` command
// stays the same across runs.
const DefaultAddr = "127.0.0.1:21210"

// Path is the MCP endpoint path.
const Path = "/mcp"

const (
	maxBodyBytes    = 64 << 10
	shutdownTimeout = 2 * time.Second
)

// Portfolio is what the tools need from the portfolio module.
type Portfolio interface {
	List() ([]portfolio.Transaction, error)
	Summary() (portfolio.Summary, error)
	Add(ctx context.Context, in portfolio.TxInput) (portfolio.ChangeResult, error)
	Import(ctx context.Context, rows []portfolio.TxInput, dryRun bool) (portfolio.ImportResult, error)
}

// Prices reports the price source health.
type Prices interface {
	Status() (pricing.Status, error)
}

// Change describes what MCP saved: the last change result and how many
// transactions were created (1 for add_transaction, N for an import).
type Change struct {
	Result portfolio.ChangeResult
	Count  int
}

// Notifier is called after transactions are saved through MCP.
type Notifier func(Change)

// Status is the server state shown in the settings screen.
type Status struct {
	Running bool   `json:"running"`
	Addr    string `json:"addr"`
	URL     string `json:"url"`
	Error   string `json:"error"` // last start failure, e.g. port in use
}

// Server is the local MCP server. Safe for concurrent use.
type Server struct {
	addr    string
	handler http.Handler

	mu    sync.Mutex
	token string
	srv   *http.Server
	err   string
}

// New builds a stopped server. notify may be nil.
func New(addr string, pf Portfolio, pr Prices, notify Notifier) *Server {
	if addr == "" {
		addr = DefaultAddr
	}
	s := &Server{addr: addr}
	ms := newMCP(pf, pr, notify)
	mh := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return ms }, &mcp.StreamableHTTPOptions{
		Stateless:           true,
		MaxRequestBodyBytes: maxBodyBytes,
	})
	mux := http.NewServeMux()
	mux.Handle(Path, mh)
	s.handler = s.guard(mux)
	return s
}

// Handler returns the guarded HTTP handler (auth, Host and Origin checks).
func (s *Server) Handler() http.Handler { return s.handler }

// SetToken replaces the accepted bearer token. "" rejects every request.
func (s *Server) SetToken(token string) {
	s.mu.Lock()
	s.token = token
	s.mu.Unlock()
}

// Start listens on the loopback address with token. It is a no-op when
// already running (the token is still updated).
func (s *Server) Start(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
	if s.srv != nil {
		return nil
	}
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		s.err = listenError(s.addr, err)
		return errors.New(s.err)
	}
	s.err = ""
	srv := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      3 * time.Minute, // imports may fetch up to 25 USD rates
		IdleTimeout:       2 * time.Minute,
	}
	s.srv = srv
	go func() { _ = srv.Serve(ln) }()
	return nil
}

// Stop shuts the server down. It is a no-op when not running.
func (s *Server) Stop() {
	s.mu.Lock()
	srv := s.srv
	s.srv, s.err = nil, ""
	s.mu.Unlock()
	if srv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close()
	}
}

// Status reports whether the server is listening.
func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{Running: s.srv != nil, Addr: s.addr, URL: "http://" + s.addr + Path, Error: s.err}
}

// guard rejects anything that is not a local, authenticated, non-browser
// request: a wrong Host (DNS rebinding), any Origin (browsers send it, Claude
// Code does not) or a missing/wrong bearer token.
func (s *Server) guard(next http.Handler) http.Handler {
	_, port, _ := net.SplitHostPort(s.addr)
	hosts := map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[strings.ToLower(r.Host)] || r.Header.Get("Origin") != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		s.mu.Lock()
		want := s.token
		s.mu.Unlock()
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if want == "" || !ok || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

func listenError(addr string, err error) string {
	// syscall.EADDRINUSE covers Unix; Windows reports WSAEADDRINUSE (10048).
	msg := err.Error()
	if errors.Is(err, syscall.EADDRINUSE) || strings.Contains(msg, "address already in use") ||
		strings.Contains(msg, "Only one usage of each socket address") {
		_, port, _ := net.SplitHostPort(addr)
		return "porta " + port + " em uso"
	}
	return "não foi possível iniciar: " + err.Error()
}
