package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"

	"automotive-workshop-api/internal/features/auth"
	"automotive-workshop-api/internal/features/customer"
	"automotive-workshop-api/internal/features/product"
	servicecatalog "automotive-workshop-api/internal/features/service-catalog"
	servicetracking "automotive-workshop-api/internal/features/service-order-tracking"
	"automotive-workshop-api/internal/features/service-order/adapter/httpapi"
	orderpostgres "automotive-workshop-api/internal/features/service-order/adapter/postgres"
	"automotive-workshop-api/internal/features/vehicle"
	"automotive-workshop-api/internal/shared/apidocs"
	"automotive-workshop-api/internal/shared/config"
	"automotive-workshop-api/internal/shared/database"
	"automotive-workshop-api/internal/shared/middleware"
	"automotive-workshop-api/internal/shared/observability"
	"automotive-workshop-api/internal/shared/token"
)

// shutdownTimeout bounds the graceful shutdown on SIGTERM (specs/observability/
// BR7): in-flight requests finish, then pending spans are flushed. It stays
// below the pod's terminationGracePeriodSeconds minus the preStop sleep.
const shutdownTimeout = 20 * time.Second

// customerLookupAdapter adapts the already-built *customer.CustomerService to
// vehicle.CustomerLookup, so internal/features/vehicle can check a
// referenced customer's existence/status (requirements.md BR1) without
// importing internal/features/customer directly (CLAUDE.md §9) — mirrors
// specs/vehicle-management/design.md §1.3.
type customerLookupAdapter struct{ service *customer.CustomerService }

func (adapter customerLookupAdapter) IsActiveCustomer(ctx context.Context, id uuid.UUID) (bool, bool, error) {
	found, err := adapter.service.Get(ctx, id)
	if errors.Is(err, customer.ErrNotFound) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, found.IsActive(), nil
}

func main() {
	logging := config.LoadLogging()
	slog.SetDefault(observability.NewLogger(os.Stdout, observability.LoggerConfig{
		Environment: logging.AppEnv,
		Level:       logging.LogLevel,
	}))
	if err := run(logging); err != nil {
		slog.Error("api stopped", "event", "api.failed", "error", err.Error())
		os.Exit(1)
	}
}

// run builds and serves the API until SIGTERM/SIGINT, returning a startup or
// serving error. Extracted from main so deferred cleanup (pool, tracing) runs
// before the process exits.
func run(logging config.LoggingConfig) error {
	configuration, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Tracing is a no-op unless OTEL_EXPORTER_OTLP_ENDPOINT is set (BR4).
	shutdownTracing, tracingEnabled, err := observability.SetupTracing(ctx, logging.AppEnv)
	if err != nil {
		return err
	}
	defer func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTracing(flushCtx); err != nil {
			slog.Warn("flushing spans failed", "error", err.Error())
		}
	}()
	slog.Info("tracing configured", "enabled", tracingEnabled)

	pool, err := database.NewPool(ctx, configuration.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokens := token.NewManager(configuration.JWTSecret, configuration.JWTTTL)
	authHandler := auth.NewHandler(auth.NewService(auth.NewRepository(pool), tokens))
	catalogHandler := servicecatalog.NewHandler(servicecatalog.NewCatalog(servicecatalog.NewRepository(pool)))
	// Every JWT route is administrative (ADR-001, specs/cpf-authentication/
	// BR8): a token issued to a customer by the CPF/CNPJ function is answered
	// 403 there, and reaches only the /api/v1/customer/me* routes below.
	requireAuth := middleware.RequireAuthWithRole(tokens, token.RoleAdmin)
	requireCustomer := middleware.RequireAuthWithRole(tokens, token.RoleCustomer)

	customerRepository := customer.NewPostgresCustomerRepository(pool)
	customerService := customer.NewCustomerService(customerRepository)

	vehicleRepository := vehicle.NewPostgresVehicleRepository(pool)
	vehicleService := vehicle.NewVehicleService(vehicleRepository, customerLookupAdapter{service: customerService})

	quoteNotifier := buildQuoteNotifier(configuration, nil)
	if configuration.ResendAPIKey == "" {
		slog.Info("RESEND_API_KEY not set - quote-sent e-mail notifications are disabled")
	}

	serviceOrderRepository := orderpostgres.NewRepository(pool)
	// Shared secret for the external quote-decision channel
	// (specs/service-order-quote-decision/design.md §5.4): fails fast like
	// JWT_SECRET, so a misconfigured deployment is caught at startup rather
	// than on the first external call.
	externalNotificationSecret := os.Getenv("EXTERNAL_NOTIFICATION_SECRET")
	if externalNotificationSecret == "" {
		return errors.New("EXTERNAL_NOTIFICATION_SECRET environment variable is not set")
	}
	// Shared secret for the external status-update tool
	// (specs/service-order-status-update/design.md §3): required, and must
	// differ from the quote-decision secret so each integration can be
	// rotated/revoked on its own (requirements.md BR4).
	externalStatusUpdateSecret := os.Getenv("EXTERNAL_STATUS_UPDATE_SECRET")
	if externalStatusUpdateSecret == "" {
		return errors.New("EXTERNAL_STATUS_UPDATE_SECRET environment variable is not set")
	}
	if externalStatusUpdateSecret == externalNotificationSecret {
		return errors.New("EXTERNAL_STATUS_UPDATE_SECRET must differ from EXTERNAL_NOTIFICATION_SECRET")
	}
	serviceOrderUseCases := buildServiceOrderUseCases(serviceOrderRepository, quoteNotifier, externalNotificationSecret, externalStatusUpdateSecret)

	productRepository := product.NewPostgresProductRepository(pool)
	productService := product.NewProductService(productRepository)

	trackingRepository := servicetracking.NewPostgresTrackingRepository(pool)
	trackingService := servicetracking.NewTrackingService(trackingRepository)

	router := http.NewServeMux()

	// Public routes (auth FR6).
	router.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			slog.WarnContext(r.Context(), "health: encoding response failed", "error", err.Error())
		}
	})
	// Readiness (D21, specs/observability/ BR6): /health stays a liveness
	// check that never touches the database; /ready pings it.
	router.HandleFunc("GET /ready", observability.ReadinessHandler(pool, observability.DefaultReadinessTimeout))
	// API documentation (D17, specs/cloud-deployment/ BR7): public. A missing
	// document disables the routes (e.g. `go run` from another directory)
	// without stopping the API; the image always ships it.
	if err := apidocs.Register(router, apidocs.SpecPath()); err != nil {
		slog.Warn("API documentation routes disabled", "error", err.Error())
	}
	router.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	// Protected routes.
	router.Handle("GET /api/v1/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))

	// Service catalog routes (specs/service-catalog, protected per RNF02).
	router.Handle("POST /api/v1/services", requireAuth(http.HandlerFunc(catalogHandler.Create)))
	router.Handle("GET /api/v1/services", requireAuth(http.HandlerFunc(catalogHandler.List)))
	router.Handle("GET /api/v1/services/{id}", requireAuth(http.HandlerFunc(catalogHandler.Get)))
	router.Handle("PATCH /api/v1/services/{id}", requireAuth(http.HandlerFunc(catalogHandler.Update)))
	router.Handle("DELETE /api/v1/services/{id}", requireAuth(http.HandlerFunc(catalogHandler.Delete)))

	// Product management routes (protected via requireAuth per RNF02).
	product.RegisterRoutes(router, productService, requireAuth)

	// Customer Management routes now require JWT on every route (RNF02 —
	// specs/auth/design.md §7's "every non-public route requires auth"
	// convention). Resolves the open decision recorded in CLAUDE.md §1/§17.2:
	// these routes were unauthenticated, and one of them
	// (GET /api/v1/customers/document/{document}) let anyone retrieve a
	// customer's name/phone/e-mail from a guessed/generated CPF/CNPJ with no
	// credential at all — see docs/security/owasp-vulnerability-and-coverage-report.md
	// VULN-01.
	customer.RegisterRoutes(router, customerService, requireAuth)

	// Vehicle Management routes require JWT on every route (RNF02 —
	// specs/vehicle-management/requirements.md §6) — reuses the same
	// requireAuth middleware built for the auth feature.
	vehicle.RegisterRoutes(router, vehicleService, requireAuth)

	// Service Order Opening's POST /api/v1/service-orders route now requires
	// JWT like every other route in this feature. Resolves the open decision
	// recorded in CLAUDE.md §1: the route accepted a customer document/plate
	// as an alternate identifier, so combined with the customer lookup above
	// it let an unauthenticated caller confirm a CPF/CNPJ was a registered
	// customer and open orders in their name — see
	// docs/security/owasp-vulnerability-and-coverage-report.md VULN-02.
	httpapi.RegisterRoutes(router, serviceOrderUseCases, requireAuth)

	// Service Order Tracking (specs/service-order-tracking, RF12): a
	// customer-facing route that deliberately never requires the
	// administrative JWT (requirements.md §4/AC10) — it validates its own
	// tracking token instead, so it is registered unwrapped, like Service
	// Order Opening's own creation route above.
	servicetracking.RegisterRoutes(router, trackingService)

	// Customer self-service routes (specs/cpf-authentication/ BR11–BR13):
	// reachable only with a role=customer token, always scoped to the token's
	// subject.
	customer.RegisterSelfRoutes(router, customerService, requireCustomer)
	httpapi.RegisterCustomerRoutes(router, serviceOrderUseCases, requireCustomer)

	// Explicit timeouts instead of http.ListenAndServe: a server with no read timeout
	// keeps slow or idle connections open indefinitely, which is a denial-of-service
	// vector (gosec G114, CWE-676 — docs/security/security-report.md, finding SAST-02).
	//
	// Handler: otelhttp creates the server span → HTTPMiddleware adds the
	// correlation id and logs the request with the span in context → mux
	// (specs/observability/design.md §1).
	server := &http.Server{
		Addr:              ":" + configuration.Port,
		Handler:           observability.WrapHandler(observability.HTTPMiddleware(nil, router)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "port", configuration.Port)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutdown signal received, draining requests")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	slog.Info("api stopped gracefully")
	return nil
}
