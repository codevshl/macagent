// Entry point: now registers an inbound handler that replies to context_sync_request.
package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"macagent/core/config"
	appctx "macagent/core/context"
	"macagent/core/control"
	"macagent/core/events"
	"macagent/core/transport"
)

type inbound struct {
	logger   *control.Logger
	client   *transport.WebSocketClient
	syncProv *appctx.SyncProvider
}

func (h *inbound) OnContextSyncRequest() {
	// Build and send a snapshot reply
	text, caret := h.syncProv.Buf.Snapshot()
	cs := events.ContextSync{
		Seq:       events.NextSeq(),
		Timestamp: time.Now().UnixMilli(),
		Text:      text,
		Caret:     caret,
	}
	if err := h.client.SendContextSync(cs); err != nil {
		h.logger.Error("Failed to send context_sync", "err", err)
	}
}

func main() {
	logger := control.NewLogger()
	logger.Info("Starting MacAgent", "app", config.AppName)

	cfg := config.Default()
	mirrorToggle := control.NewToggle(true)
	eventChan := make(chan events.KeystrokeEvent, cfg.EventBuffer)

	// Buffer + sync provider
	buf := appctx.NewBuffer(cfg.RollingBufferRunes)
	syncProv := appctx.NewSyncProvider(buf)

	ingest := transport.NewIngestServer(cfg, logger, eventChan)
	if err := ingest.Start(); err != nil {
		logger.Error("Failed to start ingest server", "err", err)
		os.Exit(1)
	}

	// Transport to iPhone
	client := transport.NewWebSocketClient(cfg, logger)

	// ⬇️ CHANGE: try to connect but do not exit on failure
	if err := client.Connect(); err != nil {
		logger.Warn("iPhone WS not available yet; will retry in background", "err", err)
	} else {
		client.StartHeartbeat(cfg.HeartbeatInterval)
	}

	// ⬇️ NEW: background reconnect loop (non-blocking)
	go func() {
		for {
			if client.IsConnected() { // add a small helper or check internal state
				time.Sleep(3 * time.Second)
				continue
			}
			if err := client.ReconnectWithBackoff(cfg, 5); err != nil {
				logger.Warn("reconnect attempt failed; will retry", "err", err)
				time.Sleep(2 * time.Second)
				continue
			}
			logger.Info("iPhone WS connected (after retry)")
			client.StartHeartbeat(cfg.HeartbeatInterval)
		}
	}()

	// Register inbound handler
	client.SetHandlers(&inbound{logger: logger, client: client, syncProv: syncProv})

	// Sender loop updates buffer and forwards events
	go func() {
		for ev := range eventChan {
			if !mirrorToggle.On() {
				continue
			}
			switch ev.Code {
			case "Backspace":
				buf.Backspace()
			case "ArrowLeft":
				buf.MoveCaret(-1)
			case "ArrowRight":
				buf.MoveCaret(1)
			default:
				if ev.Char != "" && ev.Action == events.ActionDown {
					buf.Append(ev.Char)
				}
			}
			if err := client.Send(ev); err != nil {
				logger.Error("Failed to send event", "err", err)
			}
		}
	}()

	// Mock generator until Swift capture is wired
	// go func() {
	// 	for {
	// 		ev := events.KeystrokeEvent{
	// 			Type:      "keystroke",
	// 			Seq:       events.NextSeq(),
	// 			Timestamp: time.Now().UnixMilli(),
	// 			Code:      "KeyA",
	// 			Char:      "a",
	// 			Action:    events.ActionDown,
	// 		}
	// 		eventChan <- ev
	// 		time.Sleep(1 * time.Second)
	// 	}
	// }()

	// Graceful shutdown
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	logger.Info("Shutting down MacAgent")
	ingest.Stop()
	client.Close()
}
