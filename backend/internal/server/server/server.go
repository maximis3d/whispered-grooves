package server

import "net/http"

type Server struct {
	mux *http.ServeMux
}

func new() *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return &Server{mux: mux}
}

func (s *Server) start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
