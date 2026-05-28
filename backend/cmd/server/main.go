package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/config"
	mw "github.com/anomalyco/resume-reviewer/backend/internal/middleware"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/delivery/rest"
	"github.com/anomalyco/resume-reviewer/backend/internal/pdf"
	"github.com/anomalyco/resume-reviewer/backend/internal/report"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"go.uber.org/fx"
)

func main() {
	loadDotEnv()

	app := fx.New(
		fx.Provide(
			provideConfig,
			provideLogger,
			providePDFExtractor,
			provideAIClient,
			provideReportRenderer,
			provideRepositoryTTL,
			provideEcho,
		),
		review.Module,
		fx.Invoke(registerRoutes, startServer),
		fx.NopLogger,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := app.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "fx start error:", err)
		os.Exit(1)
	}
	<-app.Done()
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopCancel()
	_ = app.Stop(stopCtx)
}

func loadDotEnv() {
	// best-effort load .env; ignore if missing.
	for _, p := range []string{".env", filepath.Join("backend", ".env")} {
		if err := godotenv.Load(p); err == nil {
			return
		}
	}
}

func provideConfig() (*config.Config, error) { return config.Load() }

func provideLogger(c *config.Config) *logrus.Logger {
	l := logrus.New()
	lvl, err := logrus.ParseLevel(c.LogLevel)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	l.SetLevel(lvl)
	l.SetFormatter(&logrus.JSONFormatter{TimestampFormat: time.RFC3339})
	return l
}

func providePDFExtractor() pdf.Extractor { return pdf.NewLedongthucExtractor() }

func provideAIClient(c *config.Config) ai.Client {
	return ai.NewOpenAIClient(c.OpenAIAPIKey, c.OpenAIBaseURL, c.OpenAIModel, time.Duration(c.OpenAITimeoutSeconds)*time.Second)
}

func provideReportRenderer() report.Renderer { return report.NewDefaultRenderer() }

func provideRepositoryTTL(c *config.Config) time.Duration {
	return time.Duration(c.ReviewTTLMinutes) * time.Minute
}

func provideEcho(c *config.Config) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Use(mw.RequestID())
	e.Use(mw.CORS(c.CORSOrigins()))
	e.Server.MaxHeaderBytes = 1 << 20
	// Cap body size at MaxUploadMB + 1 MB to allow multipart overhead.
	maxBytes := int64(c.MaxUploadMB+1) * 1024 * 1024
	e.Use(mw.BodyLimit(maxBytes))
	return e
}

func registerRoutes(e *echo.Echo, h *rest.Handler, cfg *config.Config) {
	g := e.Group("/api/v1")
	rl := mw.RateLimit(cfg.RateLimitPerHour)
	rest.Register(g, h, rl)
}

func startServer(lc fx.Lifecycle, e *echo.Echo, c *config.Config, log *logrus.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			addr := ":" + c.Port
			log.WithField("addr", addr).Info("starting http server")
			go func() {
				if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.WithError(err).Error("server stopped")
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("shutting down http server")
			return e.Shutdown(ctx)
		},
	})
}
