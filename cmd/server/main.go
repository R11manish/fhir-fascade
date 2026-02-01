package main

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	_ "github.com/medblocks/fhir-facade/docs"
	"github.com/medblocks/fhir-facade/internal/fhirutil"
	"github.com/medblocks/fhir-facade/internal/observation"
	"github.com/medblocks/fhir-facade/internal/patient"
	"github.com/medblocks/fhir-facade/internal/platform/database"
	"github.com/medblocks/fhir-facade/internal/platform/logger"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title FHIR Facade API
// @version 1.0
// @description A FHIR R4 facade server exposing Patient and Observation resources
// @host localhost:8080
// @BasePath /
// @schemes http

func main() {
	fx.New(
		fx.Provide(
			logger.New,
			database.NewDefaultConfig,
			database.NewPool,
			newGinEngine,

			patient.NewRepository,
			patient.NewService,
			patient.NewHandler,

			observation.NewRepository,
			observation.NewService,
			observation.NewHandler,
		),
		fx.Invoke(registerRoutes, startServer),
	).Run()
}

func newGinEngine() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	return r
}

func registerRoutes(
	r *gin.Engine,
	patientHandler *patient.Handler,
	observationHandler *observation.Handler,
	log *zap.Logger,
) {
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("HTTP",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	fhir := r.Group("/fhir")
	fhir.Use(fhirutil.FHIRContentType())
	fhir.Use(fhirutil.ValidateFHIRRequest())

	patientHandler.RegisterRoutes(fhir)
	observationHandler.RegisterRoutes(fhir)
}

func startServer(lc fx.Lifecycle, r *gin.Engine, pool *pgxpool.Pool, log *zap.Logger) {
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Starting FHIR server", zap.String("addr", server.Addr))
			go func() {
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Fatal("Server failed", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Shutting down server")
			return server.Shutdown(ctx)
		},
	})
}
