package main

import (
	"embed"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

//go:embed all:frontend
var assets embed.FS

var version = "dev"

// API answers the interface. It opens no network port in the Windows app.
type API struct {
	mu      sync.Mutex
	session *Session
	nextID  int
	start   string // folder dropped on the app icon

	choose func() string      // folder picker
	reveal func(string) error // opens a folder in Explorer
}

func (a *API) current() *Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.session
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, msg string) { reply(w, map[string]string{"error": msg}) }

func (a *API) open(w http.ResponseWriter, path string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := openSession(a.nextID+1, path)
	if err != nil {
		fail(w, err.Error())
		return
	}
	if a.session != nil {
		a.session.Close()
	}
	a.nextID++
	a.session = s
	go s.Measure()
	reply(w, map[string]any{"id": s.ID, "name": filepath.Base(s.Dir), "files": s.Files, "tags": s.tags, "skipped": s.Skipped})
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 3 && (parts[0] == "photo" || parts[0] == "thumb") {
		a.serveImage(w, r, parts)
		return
	}
	var in struct {
		Path string            `json:"path"`
		Tags map[string]string `json:"tags"`
		Have []int             `json:"have"`
	}
	if r.Method == http.MethodPost && r.Body != nil {
		json.NewDecoder(r.Body).Decode(&in)
	}
	switch r.URL.Path {
	case "/api/start":
		reply(w, map[string]string{"version": version, "path": a.start})
		a.start = ""
		return
	case "/api/open":
		a.open(w, in.Path)
		return
	case "/api/choose":
		if p := a.choose(); p != "" {
			a.open(w, p)
		} else {
			reply(w, map[string]bool{"cancelled": true})
		}
		return
	}
	s := a.current()
	if s == nil {
		http.NotFound(w, r)
		return
	}
	switch r.URL.Path {
	case "/api/stats":
		have := make(map[int]bool, len(in.Have))
		for _, i := range in.Have {
			have[i] = true
		}
		stats, done := s.Stats(have)
		reply(w, map[string]any{"id": s.ID, "stats": stats, "done": done})
	case "/api/tags":
		if err := s.Save(in.Tags); err != nil {
			fail(w, "Your marks could not be saved in this folder. Is it read-only?")
			return
		}
		reply(w, map[string]bool{"ok": true})
	case "/api/finish":
		if err := s.Save(in.Tags); err != nil {
			fail(w, "Photos cannot be moved in this folder. Is it read-only?")
			return
		}
		reply(w, s.Finish())
	case "/api/undo":
		reply(w, map[string]any{"errors": s.Undo(), "path": s.Dir})
	case "/api/reveal":
		a.reveal(s.Dir)
		reply(w, map[string]bool{"ok": true})
	default:
		http.NotFound(w, r)
	}
}

func (a *API) serveImage(w http.ResponseWriter, r *http.Request, parts []string) {
	s := a.current()
	i, err := strconv.Atoi(parts[2])
	if s == nil || err != nil || parts[1] != strconv.Itoa(s.ID) || i < 0 || i >= len(s.Files) {
		http.NotFound(w, r)
		return
	}
	var data []byte
	kind := "image/jpeg"
	if parts[0] == "thumb" {
		data = s.thumb(i)
	} else {
		data, _ = s.read(i)
		if strings.EqualFold(filepath.Ext(s.Files[i]), ".png") {
			kind = "image/png"
		}
	}
	if len(data) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}
