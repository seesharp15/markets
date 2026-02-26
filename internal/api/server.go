package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"

	"github.com/brianbarrecchia/markets/internal/config"
	"github.com/brianbarrecchia/markets/internal/eventbus"
)

// Server exposes HTTP + WebSocket for UI.
type Server struct {
	cfg      config.HTTPConfig
	sub      *eventbus.Subscriber
	upgrader websocket.Upgrader
}

func New(cfg config.HTTPConfig, sub *eventbus.Subscriber) *Server {
	return &Server{cfg: cfg, sub: sub, upgrader: websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}}
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK); w.Write([]byte("ok")) })
	mux.HandleFunc("/ws/stream", s.handleStream)

	srv := &http.Server{Addr: s.cfg.Addr, Handler: mux}
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("api listening on %s", s.cfg.Addr)
	return srv.ListenAndServe()
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	subject := r.URL.Query().Get("subject")
	if subject == "" {
		http.Error(w, "missing subject", http.StatusBadRequest)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	log.Printf("ws connect subject=%s from=%s", subject, r.RemoteAddr)
	natsSub, err := s.sub.Subscribe(subject, func(msg *nats.Msg) {
		_ = conn.WriteMessage(websocket.TextMessage, msg.Data)
	})
	if err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"error":"subscribe failed"}`))
		conn.Close()
		return
	}
	conn.SetReadDeadline(time.Now().Add(24 * time.Hour))
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			natsSub.Unsubscribe()
			conn.Close()
			log.Printf("ws disconnect subject=%s err=%v", subject, err)
			return
		}
	}
}

// JSON helper
func writeJSON(w http.ResponseWriter, v any) {
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}
