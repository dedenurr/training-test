package pkg

import (
	"log"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Engine *gin.Engine
	Port   string
}

func NewServer(port string) *Server {
	engine := gin.Default()
	return &Server{
		Engine: engine,
		Port:   port,
	}
}

func (s *Server) Start() {
	log.Printf("Server running on port %s\n", s.Port)
	if err := s.Engine.Run(":" + s.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
