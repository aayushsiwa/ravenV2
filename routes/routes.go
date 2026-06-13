package routes

import (
	"raven-backend/handler"
	"raven-backend/middleware"

	"github.com/gin-gonic/gin"
)

type Route struct {
	Name        string
	Method      string
	Pattern     string
	HandlerFunc gin.HandlerFunc
	TryAuth     bool
	RequireAuth bool
}

type Routes []Route

func AppRoutes(handler *handler.Handler) Routes {
	return Routes{
		{
			Name:        "ListSubscriptions",
			Method:      "GET",
			Pattern:     "/feed",
			HandlerFunc: handler.GetFeeds,
			TryAuth:     true,
		},
		{
			Name:        "Health",
			Method:      "GET",
			Pattern:     "/health",
			HandlerFunc: handler.HealthHandler,
		},
	}
}

func AttachRoutes(group *gin.RouterGroup, routes Routes, jwtSecret string) {
	for _, route := range routes {
		if route.TryAuth {
			group.Handle(route.Method, route.Pattern, middleware.Authenticate(jwtSecret, false), route.HandlerFunc)
		} else if route.RequireAuth {
			group.Handle(route.Method, route.Pattern, middleware.Authenticate(jwtSecret, true), route.HandlerFunc)
		} else {
			group.Handle(route.Method, route.Pattern, route.HandlerFunc)
		}
	}
}
