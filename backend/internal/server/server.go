package server

import (
	"database/sql"
	"net/http"
)

type Server struct {
	mux *http.ServeMux
	db  *sql.DB
}

func New(db *sql.DB) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("server is up and running, oh yeah!!!"))
	})

	return &Server{mux: mux, db: db}
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
