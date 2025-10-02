// Purpose: accept keystrokes from SwiftAgent over localhost WebSocket and
// fan them into the agent's event channel using our canonical schema.

package transport

import (
	"encoding/json"
	"net/http"
	"time"

	"macagent/core/config"
	"macagent/core/control"
	"macagent/core/events"

	"github.com/gorilla/websocket"
)

type IngestServer struct {
	cfg    config.Config
	logger *control.Logger
	up     websocket.Upgrader
	srv    *http.Server
	sinkCh chan<- events.KeystrokeEvent // where we forward normalized events
}

func NewIngestServer(cfg config.Config, logger *control.Logger, sink chan<- events.KeystrokeEvent) *IngestServer {
	return &IngestServer{
		cfg:    cfg,
		logger: logger,
		sinkCh: sink,
		up: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true }, // localhost only
		},
	}
}

func (s *IngestServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc(s.cfg.IngestPath, s.handleWS)

	s.srv = &http.Server{
		Addr:         s.cfg.IngestAddr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	s.logger.Info("Ingest server listening", "addr", s.cfg.IngestAddr, "path", s.cfg.IngestPath)
	go func() {
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("Ingest server error", "err", err)
		}
	}()
	return nil
}

func (s *IngestServer) Stop() error {
	if s.srv == nil {
		return nil
	}
	return s.srv.Close()
}

// Payload coming from SwiftAgent (matches its Keystroke model)
type swiftKeystroke struct {
	Code        string   `json:"code"`
	Char        string   `json:"char"`
	Modifiers   []string `json:"modifiers"`
	Action      string   `json:"action"`      // "down" | "up" | "repeatKey"
	TimestampMs int64    `json:"timestampMs"` // epoch ms
}

func (s *IngestServer) handleWS(w http.ResponseWriter, r *http.Request) {
	// Optional: simple token gate
	if tok := s.cfg.IngestToken; tok != "" && r.URL.Query().Get("token") != tok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	conn, err := s.up.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error("WS upgrade failed", "err", err)
		return
	}
	defer conn.Close()
	s.logger.Info("SwiftAgent connected to ingest WS")

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			s.logger.Warn("WS read closed", "err", err)
			return
		}
		var sk swiftKeystroke
		if err := json.Unmarshal(data, &sk); err != nil {
			s.logger.Warn("bad swift keystroke JSON", "err", err)
			continue
		}
		// Normalize to canonical event
		ev := events.KeystrokeEvent{
			Type:      "keystroke",
			Seq:       events.NextSeq(),
			Timestamp: sk.TimestampMs,
			Code:      sk.Code,
			Char:      sk.Char,
			Modifiers: sk.Modifiers,
			Action:    normalizeAction(sk.Action),
		}
		select {
		case s.sinkCh <- ev:
		default:
			// backpressure: drop oldest would be more complex; for now, log
			s.logger.Warn("event sink full; dropping")
		}
	}
}

func normalizeAction(a string) events.Action {
	switch a {
	case "down":
		return events.ActionDown
	case "up":
		return events.ActionUp
	case "repeatKey", "repeat":
		return events.ActionRepeat
	default:
		return events.ActionDown
	}
}
