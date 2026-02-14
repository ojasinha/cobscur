package proxy

import (
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/ojasinha/cobscur/internal/analytics"
	"github.com/ojasinha/cobscur/internal/logger"
	"github.com/ojasinha/cobscur/internal/scrub"
	"github.com/ojasinha/cobscur/pkg/config"
)

type Stats struct {
	mu              sync.Mutex
	RequestCount    int
	BlockedTrackers int
}

func (s *Stats) Increment() {
	s.mu.Lock()
	s.RequestCount++
	s.mu.Unlock()
}

func (s *Stats) IncrementBlocked() {
	s.mu.Lock()
	s.BlockedTrackers++
	s.mu.Unlock()
}

func (s *Stats) Get() (requests int, blocked int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.RequestCount, s.BlockedTrackers
}

type Server struct {
	client *http.Client
	stats *Stats
	config *config.Config
	logger *logger.Logger
	quietMode bool
}

func New(cfg *config.Config, quietMode bool) *Server {
	pLogger, err := logger.New("log.jsonl")
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}

	return &Server{
		client: &http.Client{},
		stats: &Stats{},
		config: cfg,
		logger: pLogger,
		quietMode: quietMode,
	}
}

func (p *Server) logf(format string, v ...any) {
	if !p.quietMode {
		log.Printf(format, v...)
	}
}

func (p *Server) logln(v ...any) {
	if !p.quietMode {
		log.Println(v...)
	}
}

func (p *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.handleHTTPS(w, r)
		return
	}

	p.handleHTTP(w, r)
}

func (p *Server) handleHTTPS(w http.ResponseWriter, r *http.Request) {
	p.stats.Increment()
	requests, blocked := p.stats.Get()

	p.logf("CONNECT #%d (%d blocked): %s", requests, blocked, r.Host)

	if p.config.BlockTrackers && analytics.IsTracker("https://"+r.Host) {
		p.stats.IncrementBlocked()
		_, blocked = p.stats.Get()

		trackerType := analytics.GetTrackerType("https://" + r.Host)
		p.logf("BLOCKED HTTPS [%s] (Total blocked: %d): %s", trackerType, blocked, r.Host)

		p.logger.LogBlockedTracker("https://"+r.Host, trackerType)

		http.Error(w, "Blocked", http.StatusForbidden)
		return
	}

	p.logger.LogAllowedRequest("https://" + r.Host)

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		p.logln("Hijacking not supported")
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		p.logf("Hijack error: %v", err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer clientConn.Close()

	destConn, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		p.logf("Failed to connect to %s: %v", r.Host, err)
		clientConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}
	defer destConn.Close()

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	p.logf("Tunnel established: %s", r.Host)

	go func() {
		io.Copy(destConn, clientConn)
		destConn.Close()
	}()

	io.Copy(clientConn, destConn)

	p.logf("Tunnel closed: %s", r.Host)
}

func (p *Server) handleHTTP(w http.ResponseWriter, r *http.Request) {
	p.stats.Increment()
	requests, blocked := p.stats.Get()

	if p.config.BlockTrackers {
		isTracker := analytics.IsTracker(r.URL.String())
		isAnalytics := analytics.IsAnalyticsRequest(r.URL.String())

		if isTracker || isAnalytics {
			p.stats.IncrementBlocked()
			_, blocked = p.stats.Get()

			trackerType := analytics.GetTrackerType(r.URL.String())
			p.logf("BLOCKED [%s] (Total blocked: %d): %s", trackerType, blocked, r.URL.String())

			p.logger.LogBlockedTracker(r.URL.String(), trackerType)

			w.Header().Set("Content-Type", "image/gif")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte{
				0x47, 0x49, 0x46, 0x38,
				0x39, 0x61, 0x01, 0x00,
				0x01, 0x00, 0x80, 0x00,
				0x00, 0xff, 0xff, 0xff,
				0x00, 0x00, 0x00, 0x21,
				0xf9, 0x04, 0x01, 0x00,
				0x00, 0x00, 0x00, 0x2c,
				0x00, 0x00, 0x00, 0x00,
				0x01, 0x00, 0x01, 0x00,
				0x00, 0x02, 0x02, 0x44,
				0x01, 0x00, 0x3b})
			return
		}
	}

	p.logf("Request #%d (%d blocked): %s %s", requests, blocked, r.Method, r.URL.String())

	p.logger.LogAllowedRequest(r.URL.String())

	proxyReq, err := http.NewRequest(r.Method, r.URL.String(), r.Body)
	if err != nil {
		p.logf("Error creating request: %s", err)
		http.Error(w, "Proxy error", http.StatusInternalServerError)
		return
	}

	proxyReq.Header = r.Header.Clone()

	originalUA := p.applyScrubbing(proxyReq)

	if originalUA != "" {
		p.logger.LogStrippedHeaders(r.URL.String(), originalUA)
	}

	resp, err := p.client.Do(proxyReq)
	if err != nil {
		p.logf("Error forwarding request: %s", err)
		http.Error(w, "Proxy error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)

	bytesWritten, _ := io.Copy(w, resp.Body)

	p.logf("Response #%d: %d (%d bytes)", requests, resp.StatusCode, bytesWritten)
}

func (p *Server) applyScrubbing(req *http.Request) string {
	p.logf("Privacy Level: %s", p.config.PrivacyLevel)

	var originalUA string

	if p.config.StripUserAgent {
		originalUA = scrub.StripUserAgent(req)
		p.logf("   User-Agent: %s → Mozilla/5.0 (Privacy)", originalUA)
	}

	if p.config.RemoveTrackingHeaders {
		scrub.RemoveTrackingHeaders(req)
		p.logln("   Removed tracking headers")
	}

	if p.config.GeneralizeLanguage {
		originalLang := scrub.GeneralizeAcceptLanguage(req)
		if originalLang != "" {
			p.logf("   Accept-Language: %s → %s", originalLang, req.Header.Get("Accept-Language"))
		}
	}

	if p.config.SimplifyEncoding {
		originalEncoding := scrub.SimplifyAcceptEncoding(req)
		p.logf("   Accept-Encoding: %s → gzip", originalEncoding)
	}

	return originalUA
}

func (p *Server) GetRequestStats() (requests int, blocked int) {
	return p.stats.Get()
}

func (p *Server) GetConfig() *config.Config {
	return p.config
}

func (p *Server) GetLoggerSummary() map[string]int {
	return p.logger.GetSummary()
}

func (p *Server) GetRecentLogs(limit int) []any {
	events := p.logger.GetRecentEvents(limit)
	result := make([]any, len(events))
	for i, event := range events {
		result[i] = event
	}
	return result
}

func (p *Server) Shutdown() {
	if !p.quietMode {
		p.logger.PrintSummary()
	}
	p.logger.Close()
}
