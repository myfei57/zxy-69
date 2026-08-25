package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	router *chi.Mux
}

func NewServer(router *chi.Mux) *Server {
	return &Server{router: router}
}

func (s *Server) Handler() http.Handler {
	return s.router
}
