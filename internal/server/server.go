package server

import (
	"encoding/json"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/DSAD4332/assignment2/internal/model"
	"github.com/DSAD4332/assignment2/internal/store"
)

type Server struct {
	data         *store.Store[string, string]
	requestCount atomic.Uint64
	startTime    time.Time
}

func New(data *store.Store[string, string]) *Server {
	return &Server{
		data:      data,
		startTime: time.Now(),
	}
}

func (s *Server) Stats() (uint64, int) {
	return s.requestCount.Load(), s.data.Len()
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /data", s.createData)
	mux.HandleFunc("GET /data", s.listData)
	mux.HandleFunc("GET /data/{key}", s.getData)
	mux.HandleFunc("DELETE /data/{key}", s.deleteData)
	mux.HandleFunc("GET /stats", s.getStats)

	return s.countRequests(mux)
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requestCount.Add(1)

		next.ServeHTTP(&jsonFallbackWriter{
			ResponseWriter: w,
		}, r)
	})
}

func (s *Server) createData(w http.ResponseWriter, r *http.Request) {
	var request model.DataRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if request.Key == "" || request.Value == "" {
		writeError(w, http.StatusBadRequest, "key and value are required")
		return
	}

	s.data.Set(request.Key, request.Value)

	response := model.DataResponse{
		Key:   request.Key,
		Value: request.Value,
	}

	writeJSON(w, http.StatusCreated, response)
}

func (s *Server) listData(w http.ResponseWriter, r *http.Request) {
	data := s.data.Snapshot()

	writeJSON(w, http.StatusOK, data)
}

func (s *Server) getData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	value, exists := s.data.Get(key)

	if !exists {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}

	response := model.DataResponse{
		Key:   key,
		Value: value,
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) deleteData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if !s.data.Delete(key) {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}

	response := model.DataResponse{
		Key: key,
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	response := model.StatsResponse{
		Requests:      s.requestCount.Load(),
		Keys:          s.data.Len(),
		UptimeSeconds: int64(time.Since(s.startTime).Seconds()),
	}

	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	response := model.ErrorResponse{
		Error: message,
	}

	writeJSON(w, status, response)
}

type jsonFallbackWriter struct {
	http.ResponseWriter
	wroteHeader  bool
	suppressBody bool
}

func (w *jsonFallbackWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}

	w.wroteHeader = true

	if (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) &&
		w.Header().Get("Content-Type") != "application/json" {
		w.suppressBody = true
		w.Header().Set("Content-Type", "application/json")

		w.ResponseWriter.WriteHeader(status)

		message := "not found"

		if status == http.StatusMethodNotAllowed {
			message = "method not allowed"
		}

		body, _ := json.Marshal(model.ErrorResponse{
			Error: message,
		})

		_, _ = w.ResponseWriter.Write(append(body, '\n'))
		return
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *jsonFallbackWriter) Write(data []byte) (int, error) {
	if w.suppressBody {
		return len(data), nil
	}

	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}

	return w.ResponseWriter.Write(data)
}
