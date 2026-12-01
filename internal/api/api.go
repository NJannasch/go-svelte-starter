package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Item struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
}

type Event struct {
	TS      time.Time `json:"ts"`
	Type    string    `json:"type"`
	Message string    `json:"message"`
}

type Server struct {
	version   string
	startedAt time.Time
	mu        sync.RWMutex
	nextID    int
	items     []Item
	subs      map[chan Event]struct{}
}

func New(version string) *Server {
	now := time.Now().UTC()
	return &Server{
		version:   version,
		startedAt: now,
		nextID:    3,
		items: []Item{
			{ID: 1, Title: "Single static Go binary with embedded Svelte 5 UI", Category: "core", CreatedAt: now},
			{ID: 2, Title: "Live SSE stream + Dark/Light responsive tile layout", Category: "ui", CreatedAt: now},
		},
		subs: map[chan Event]struct{}{},
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/status", s.handleStatus)
	mux.HandleFunc("GET /api/v1/items", s.handleListItems)
	mux.HandleFunc("POST /api/v1/items", s.handleCreateItem)
	mux.HandleFunc("DELETE /api/v1/items/{id}", s.handleDeleteItem)
	mux.HandleFunc("GET /api/v1/events/stream", s.handleStream)
	return mux
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	itemCount := len(s.items)
	subCount := len(s.subs)
	s.mu.RUnlock()

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	writeJSON(w, http.StatusOK, map[string]any{
		"version":       s.version,
		"uptime_sec":    int64(time.Since(s.startedAt).Seconds()),
		"items":         itemCount,
		"subscribers":   subCount,
		"goroutines":    runtime.NumGoroutine(),
		"heap_alloc_kb": mem.HeapAlloc / 1024,
		"generated_at":  time.Now().UTC(),
	})
}

func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	out := make([]Item, len(s.items))
	copy(out, s.items)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req struct {
		Title    string `json:"title"`
		Category string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || len(req.Title) > 160 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title must be 1..160 characters"})
		return
	}
	req.Category = strings.TrimSpace(req.Category)
	if req.Category == "" {
		req.Category = "general"
	}

	s.mu.Lock()
	item := Item{
		ID:        s.nextID,
		Title:     req.Title,
		Category:  req.Category,
		CreatedAt: time.Now().UTC(),
	}
	s.nextID++
	s.items = append([]Item{item}, s.items...)
	if len(s.items) > 200 {
		s.items = s.items[:200]
	}
	s.mu.Unlock()

	s.broadcast(Event{
		TS:      item.CreatedAt,
		Type:    "item_created",
		Message: fmt.Sprintf("[%s] %s", item.Category, item.Title),
	})
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	var targetID int
	if _, err := fmt.Sscanf(r.PathValue("id"), "%d", &targetID); err != nil || targetID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	s.mu.Lock()
	found := false
	next := s.items[:0]
	for _, it := range s.items {
		if it.ID == targetID {
			found = true
			continue
		}
		next = append(next, it)
	}
	s.items = next
	s.mu.Unlock()

	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	s.broadcast(Event{
		TS:      time.Now().UTC(),
		Type:    "item_deleted",
		Message: fmt.Sprintf("Removed item #%d", targetID),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan Event, 32)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}()

	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()

	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			_, _ = fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		case ev := <-ch:
			b, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "event: event\ndata: %s\n\n", b)
			flusher.Flush()
		}
	}
}

func (s *Server) broadcast(ev Event) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
