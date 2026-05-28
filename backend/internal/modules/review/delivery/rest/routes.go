package rest

import "github.com/labstack/echo/v4"

// Register attaches the review module routes to the given group.
// rateLimit is a middleware applied only to mutating endpoints (Create).
func Register(g *echo.Group, h *Handler, rateLimit echo.MiddlewareFunc) {
	g.GET("/health", h.Health)
	g.POST("/reviews", h.Create, rateLimit)
	g.GET("/reviews/:id", h.Get)
	g.GET("/reviews/:id/report", h.Report)
	g.POST("/reviews/:id/optimize", h.OptimizeCV, rateLimit)
	g.POST("/render/text-pdf", h.RenderTextPDF)
}
