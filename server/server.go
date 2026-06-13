package server

import (
	"raven-backend/config"
	"raven-backend/handler"
	"raven-backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Router  *gin.Engine
	Handler *handler.Handler
	Config  *config.Config
}

func (s *Server) RegisterRoutes() {
	router := s.Router
	api := router.Group("/api/v1")
	routes.AttachRoutes(api, routes.AppRoutes(s.Handler), s.Config.AuthSecret)
}

func NewServer(cfg *config.Config, handler *handler.Handler) *Server {
	// Initialize custom validators
	//customerrors.InitializeValidators()

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL, "http://192.168.1.4"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		AllowCredentials: true,
	}))

	srv := &Server{
		Router:  router,
		Config:  cfg,
		Handler: handler,
	}

	srv.RegisterRoutes()
	return srv
}
