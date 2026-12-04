// Package server implements the loopback-only HTTP API and embedded SPA viewer
// for loaftap diagnostic traces, live audits, and statistical diff scorecards.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/imadeddinedz/loaftap/internal/types"
	"github.com/imadeddinedz/loaftap/ui"
)

const (
	defaultListenAddr = "127.0.0.1:0"
	reservedPortA     = 45157
	reservedPortB     = 45158
)

// Config configures the loopback diagnostic server.
type Config struct {
	Addr     string
	Traces   []*types.AuditTrace
	RunAudit types.AuditRunner
	RunDiff  types.DiffRunner
}

// Server serves the embedded loaftap UI and JSON API strictly on loopback.
type Server struct {
	cfg     Config
	distFS  fs.FS
	handler http.Handler

	mu        sync.RWMutex
	traces    []*types.AuditTrace
	ln        net.Listener
	boundAddr string
	httpSrv   *http.Server
	serving   bool
	closed    bool
}

type traceSummary struct {
	Index         int                  `json:"index"`
	TargetURL     string               `json:"targetUrl"`
	CapturedAt    time.Time            `json:"capturedAt"`
	Mode          string               `json:"mode"`
	Iterations    int                  `json:"iterations"`
	Metrics       types.SummaryMetrics `json:"metrics"`
	LoAFCount     int                  `json:"loafCount"`
	FindingCount  int                  `json:"findingCount"`
	HasQuarantine bool                 `json:"hasQuarantine"`
	HasPrune      bool                 `json:"hasPrune"`
}

type diffRequest struct {
	BaseIndex  *int                 `json:"baseIndex,omitempty"`
	PRIndex    *int                 `json:"prIndex,omitempty"`
	Base       *types.AuditTrace    `json:"base,omitempty"`
	PR         *types.AuditTrace    `json:"pr,omitempty"`
	Thresholds types.DiffThresholds `json:"thresholds"`
}

// New validates loopback binding constraints, opens the TCP listener, and builds the HTTP handler.
func New(cfg Config) (*Server, error) {
	addr := strings.TrimSpace(cfg.Addr)
	if addr == "" {
		addr = defaultListenAddr
	}
	if err := validateLoopbackAddr(addr); err != nil {
		return nil, err
	}

	distFS, err := ui.DistFS()
	if err != nil {
		return nil, fmt.Errorf("load embedded ui: %w", err)
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", addr, err)
	}

	traces := make([]*types.AuditTrace, 0, len(cfg.Traces))
	for _, t := range cfg.Traces {
		if t != nil {
			traces = append(traces, t)
		}
	}

	s := &Server{
		cfg:       cfg,
		distFS:    distFS,
		traces:    traces,
		ln:        ln,
		boundAddr: ln.Addr().String(),
	}
	s.handler = s.buildHandler()
	s.httpSrv = &http.Server{
		Addr:              s.boundAddr,
		Handler:           s.handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return s, nil
}

// ListenAndServe begins serving HTTP requests on the bound loopback listener.
func (s *Server) ListenAndServe() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return http.ErrServerClosed
	}
	s.serving = true
	ln := s.ln
	s.mu.Unlock()

	return s.httpSrv.Serve(ln)
}

// Handler returns the root HTTP handler (protected by DNS-rebinding Host validation).
func (s *Server) Handler() http.Handler {
	return s.handler
}

// Addr returns the bound loopback address (host:port).
func (s *Server) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.boundAddr
}

// Shutdown gracefully stops the HTTP server and closes the listener.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	wasServing := s.serving
	ln := s.ln
	s.mu.Unlock()

	if !wasServing && ln != nil {
		return ln.Close()
	}
	return s.httpSrv.Shutdown(ctx)
}

func validateLoopbackAddr(addr string) error {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", addr, err)
	}
	if host == "" {
		return fmt.Errorf("refusing non-loopback wildcard listen address %q", addr)
	}
	if !isLoopbackHost(host) {
		return fmt.Errorf("refusing non-loopback listen host %q", host)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port < 0 || port > 65535 {
		return fmt.Errorf("invalid port %q in listen address %q", portStr, addr)
	}
	if port == reservedPortA || port == reservedPortB {
		return fmt.Errorf("refusing reserved port %d", port)
	}
	return nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isAllowedRequestHost enforces the DNS-rebinding guard on HTTP Host headers.
func isAllowedRequestHost(rawHost string) bool {
	rawHost = strings.TrimSpace(rawHost)
	if rawHost == "" {
		return false
	}

	if strings.HasPrefix(rawHost, "[") {
		if strings.HasSuffix(rawHost, "]") {
			return rawHost == "[::1]"
		}
		h, p, err := net.SplitHostPort(rawHost)
		if err != nil || h != "::1" {
			return false
		}
		return isValidHTTPPort(p)
	}

	if strings.Contains(rawHost, ":") {
		h, p, err := net.SplitHostPort(rawHost)
		if err != nil {
			return false
		}
		if h != "127.0.0.1" && !strings.EqualFold(h, "localhost") {
			return false
		}
		return isValidHTTPPort(p)
	}

	return rawHost == "127.0.0.1" || strings.EqualFold(rawHost, "localhost")
}

func isValidHTTPPort(portStr string) bool {
	p, err := strconv.Atoi(portStr)
	return err == nil && p >= 1 && p <= 65535
}

func (s *Server) buildHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/traces", s.handleTraces)
	mux.HandleFunc("/api/traces/", s.handleTraceByIndex)
	mux.HandleFunc("/api/audit", s.handleAudit)
	mux.HandleFunc("/api/diff", s.handleDiff)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSONError(w, http.StatusNotFound, "api endpoint not found")
	})

	fileSrv := http.FileServer(http.FS(s.distFS))
	mux.Handle("/", fileSrv)

	return s.securityMiddleware(mux)
}

func (s *Server) securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAllowedRequestHost(r.Host) {
			writeJSONError(w, http.StatusForbidden, "forbidden: Host header must be localhost, 127.0.0.1, or [::1]")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self';")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD")
		return
	}
	s.mu.RLock()
	count := len(s.traces)
	addr := s.boundAddr
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"addr":   addr,
		"traces": count,
		"capabilities": map[string]bool{
			"audit": s.cfg.RunAudit != nil,
			"diff":  s.cfg.RunDiff != nil,
		},
	})
}

func (s *Server) handleTraces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD")
		return
	}
	s.mu.RLock()
	summaries := make([]traceSummary, 0, len(s.traces))
	for i, t := range s.traces {
		summaries = append(summaries, traceSummary{
			Index:         i,
			TargetURL:     t.TargetURL,
			CapturedAt:    t.CapturedAt,
			Mode:          t.Mode,
			Iterations:    t.Iterations,
			Metrics:       t.Metrics,
			LoAFCount:     len(t.LoAFEntries),
			FindingCount:  len(t.Findings),
			HasQuarantine: t.Quarantine != nil && t.Quarantine.Enabled,
			HasPrune:      t.Prune != nil && t.Prune.Generated,
		})
	}
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"traces": summaries,
		"count":  len(summaries),
	})
}

func (s *Server) handleTraceByIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD")
		return
	}
	idxStr := strings.TrimPrefix(r.URL.Path, "/api/traces/")
	if idxStr == "" || strings.Contains(idxStr, "/") {
		writeJSONError(w, http.StatusNotFound, "trace not found")
		return
	}
	idx, err := strconv.Atoi(idxStr)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid trace index")
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if idx < 0 || idx >= len(s.traces) {
		writeJSONError(w, http.StatusNotFound, "trace index out of range")
		return
	}
	writeJSON(w, http.StatusOK, s.traces[idx])
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	if s.cfg.RunAudit == nil {
		writeJSONError(w, http.StatusNotImplemented, "live audit runner is not configured")
		return
	}

	var auditCfg types.AuditConfig
	if err := decodeJSONBody(r.Body, 1<<20, &auditCfg); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateTargetURL(auditCfg.TargetURL); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if auditCfg.Iterations <= 0 {
		auditCfg.Iterations = 1
	}
	if auditCfg.Width <= 0 {
		auditCfg.Width = 1280
	}
	if auditCfg.Height <= 0 {
		auditCfg.Height = 800
	}

	trace, err := s.cfg.RunAudit(r.Context(), auditCfg)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("audit failed: %v", err))
		return
	}
	if trace == nil {
		writeJSONError(w, http.StatusInternalServerError, "audit runner returned empty trace")
		return
	}

	s.mu.Lock()
	idx := len(s.traces)
	s.traces = append(s.traces, trace)
	s.mu.Unlock()

	w.Header().Set("X-Trace-Index", strconv.Itoa(idx))
	writeJSON(w, http.StatusOK, trace)
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	if s.cfg.RunDiff == nil {
		writeJSONError(w, http.StatusNotImplemented, "diff runner is not configured")
		return
	}

	var req diffRequest
	if err := decodeJSONBody(r.Body, 8<<20, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	base, err := s.resolveTrace(req.Base, req.BaseIndex, "base")
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errTraceNotFound) {
			status = http.StatusNotFound
		}
		writeJSONError(w, status, err.Error())
		return
	}
	pr, err := s.resolveTrace(req.PR, req.PRIndex, "pr")
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errTraceNotFound) {
			status = http.StatusNotFound
		}
		writeJSONError(w, status, err.Error())
		return
	}

	if req.Thresholds.Alpha == 0 {
		req.Thresholds.Alpha = 0.05
	}
	if req.Thresholds.MinCliffsDelta == 0 {
		req.Thresholds.MinCliffsDelta = 0.33
	}

	report := s.cfg.RunDiff(base, pr, req.Thresholds)
	if report == nil {
		writeJSONError(w, http.StatusInternalServerError, "diff runner returned empty report")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

var errTraceNotFound = errors.New("trace not found")

func (s *Server) resolveTrace(inline *types.AuditTrace, index *int, label string) (*types.AuditTrace, error) {
	if inline != nil {
		return inline, nil
	}
	if index == nil {
		return nil, fmt.Errorf("missing %s trace or %sIndex", label, label)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if *index < 0 || *index >= len(s.traces) {
		return nil, fmt.Errorf("%w: %sIndex %d out of range", errTraceNotFound, label, *index)
	}
	return s.traces[*index], nil
}

func validateTargetURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("targetUrl must be a valid http or https URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("targetUrl scheme must be http or https")
	}
	return nil
}

func decodeJSONBody(body io.ReadCloser, maxBytes int64, dst any) error {
	defer body.Close()
	limited := io.LimitReader(body, maxBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return fmt.Errorf("read request body: %w", err)
	}
	if int64(len(raw)) > maxBytes {
		return errors.New("request body exceeds maximum allowed size")
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("invalid JSON payload: %w", err)
	}
	return nil
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
