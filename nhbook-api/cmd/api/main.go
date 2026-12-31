// @title           NHBook API
// @version         1.0
// @description     API cho hệ thống bán sách
// @termsOfService  https://example.com/terms/

// @contact.name   Anh Quan
// @contact.email  nguyenanhquandev@gmail.com

// @host      localhost:5555
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer " followed by the access token from login

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	stdlog "log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/NewHorizonIT/nhbook-api/docs"
	authModule "github.com/NewHorizonIT/nhbook-api/internal/modules/auth"
	bookModule "github.com/NewHorizonIT/nhbook-api/internal/modules/book"
	cartModule "github.com/NewHorizonIT/nhbook-api/internal/modules/cart"
	orderModule "github.com/NewHorizonIT/nhbook-api/internal/modules/order"
	paymentModule "github.com/NewHorizonIT/nhbook-api/internal/modules/payment"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/infrastructure/cache"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/infrastructure/database"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/NewHorizonIT/nhbook-api/pkg/logger"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	cnf, err := config.Load(config.Path())
	if err != nil {
		stdlog.Fatalf("load config: %v", err)
	}

	log, err := logger.InitLogger(&cnf.Log)
	if err != nil {
		stdlog.Fatalf("init logger: %v", err)
	}

	err = run(cnf, log)
	if err != nil {
		log.Error.Error("Server stopped", zap.Error(err))
	}
	logger.Sync(log)
	if err != nil {
		os.Exit(1)
	}
}

// run starts the API and blocks until SIGINT/SIGTERM or a fatal error.
// The database and Redis are closed only after the server has stopped.
func run(cnf *config.Config, log *logger.Logger) error {
	db, err := database.InitDB(&cnf.Db)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() { _ = db.Close() }()
	log.App.Info("Database connection established successfully")

	// Not used by any module yet; kept for refresh tokens.
	redis, err := cache.NewRedisCache(cnf.Redis)
	if err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}
	defer func() { _ = redis.Close(context.Background()) }()
	log.App.Info("Redis connection established successfully")

	if !cnf.App.DevelopmentMode {
		gin.SetMode(gin.ReleaseMode)
	}

	srv := &http.Server{
		Addr:              net.JoinHostPort(cnf.App.Host, strconv.Itoa(cnf.App.Port)),
		Handler:           newRouter(cnf, log, db),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	// Signals are caught only from here on, so Ctrl+C ends a slow startup at once.
	// After the first one, stop restores the default: a second Ctrl+C force quits.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	return serve(ctx, srv, log.App)
}

// serve runs srv until ctx is done, then lets in-flight requests finish.
func serve(ctx context.Context, srv *http.Server, log *zap.Logger) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	log.Info("Starting server", zap.String("addr", srv.Addr))

	select {
	case err := <-serveErr:
		return fmt.Errorf("listen on %s: %w", srv.Addr, err)
	case <-ctx.Done():
	}

	log.Info("Shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down server: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func newRouter(cnf *config.Config, log *logger.Logger, db *sql.DB) *gin.Engine {
	// Register routes
	router := gin.Default()
	apiGroup := router.Group("/api/v1")
	// Check API health
	apiGroup.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"status": "OK",
		})
	})

	// Initialize swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// User requests middleware
	apiGroup.Use(middlewares.RequestLogger(log.Request))

	requireAuth := middlewares.RequireAuth(cnf.JWT)

	// ========== Initialize Modules ==========
	// Auth Module
	auth := authModule.NewAuthModule(db, *cnf)
	auth.RegisterRoutes(apiGroup)
	log.App.Info("Auth module initialized successfully")

	// Book Module
	book := bookModule.NewBookModule(db)
	book.RegisterRoutes(apiGroup, requireAuth)
	log.App.Info("Book module initialized successfully")

	// Cart Module
	cart := cartModule.NewCartModule(db)
	cart.RegisterRoutes(apiGroup, requireAuth)
	log.App.Info("Cart module initialized successfully")

	// Order Module
	order := orderModule.NewOrderModule(db)
	order.RegisterRoutes(apiGroup, requireAuth)
	log.App.Info("Order module initialized successfully")

	// Payment Module
	payment := paymentModule.NewPaymentModule(db)
	payment.RegisterRoutes(apiGroup, requireAuth)
	log.App.Info("Payment module initialized successfully")

	return router
}
