package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/rin2yh/go-react-wasm2go/examples/fullstack/message"
)

const maxBody = 16 << 10

type store struct {
	mu       sync.Mutex
	messages []message.Message
}

func New() http.Handler {
	s := &store{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+message.Path, s.load)
	mux.HandleFunc("POST "+message.Path, s.save)
	return mux
}

func (s *store) load(w http.ResponseWriter, r *http.Request) {
	q := r.FormValue("q")
	found := []message.Message{}
	s.mu.Lock()
	for _, m := range s.messages {
		if strings.Contains(m.Name, q) || strings.Contains(m.Text, q) {
			found = append(found, m)
		}
	}
	s.mu.Unlock()
	reply(w, http.StatusOK, found)
}

func (s *store) save(w http.ResponseWriter, r *http.Request) {
	var d message.Draft
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&d); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if p := d.Validate(); p != (message.Problems{}) {
		reply(w, http.StatusUnprocessableEntity, p)
		return
	}
	s.mu.Lock()
	m := message.Message{ID: len(s.messages) + 1, Draft: d.Trim()}
	s.messages = append(s.messages, m)
	s.mu.Unlock()
	reply(w, http.StatusCreated, m)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}
