package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"automotive-workshop-api/internal/features/auth"
	"automotive-workshop-api/internal/features/customer"
	"automotive-workshop-api/internal/features/service-order/adapter/httpapi"
	orderpostgres "automotive-workshop-api/internal/features/service-order/adapter/postgres"
	"automotive-workshop-api/internal/shared/middleware"
	"automotive-workshop-api/internal/shared/token"
)

// customerAuthSecret is the HS256 secret shared by the API and, in a deployed
// environment, by the CPF/CNPJ authentication function (D4). Tests that need
// a "function-issued" token sign with it directly.
const customerAuthSecret = "integration-test-secret"

// customerAuthServer wires the routes specs/cpf-authentication/ touches the
// way cmd/api does: every administrative route behind role=admin, the
// /api/v1/customer/me* routes behind role=customer.
type customerAuthServer struct {
	pool       *pgxpool.Pool
	url        string
	adminToken string
	tokens     *token.Manager
}

func newCustomerAuthServer(t *testing.T) customerAuthServer {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, testDatabaseURL())
	if err != nil {
		t.Skipf("skipping integration test: cannot create pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("skipping integration test: database unreachable (start it with `docker compose up -d db`): %v", err)
	}
	t.Cleanup(pool.Close)

	tokens := token.NewManager(customerAuthSecret, time.Hour)
	requireAdmin := middleware.RequireAuthWithRole(tokens, token.RoleAdmin)
	requireCustomer := middleware.RequireAuthWithRole(tokens, token.RoleCustomer)

	authHandler := auth.NewHandler(auth.NewService(auth.NewRepository(pool), tokens))
	customerService := customer.NewCustomerService(customer.NewPostgresCustomerRepository(pool))
	useCases := newServiceOrderUseCases(orderpostgres.NewRepository(pool), testExternalNotificationSecret, testExternalStatusSecret)

	router := http.NewServeMux()
	router.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	router.Handle("GET /api/v1/auth/me", requireAdmin(http.HandlerFunc(authHandler.Me)))
	customer.RegisterRoutes(router, customerService, requireAdmin)
	customer.RegisterSelfRoutes(router, customerService, requireCustomer)
	httpapi.RegisterRoutes(router, useCases, requireAdmin)
	httpapi.RegisterCustomerRoutes(router, useCases, requireCustomer)

	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	return customerAuthServer{pool: pool, url: server.URL, adminToken: loginAsAdmin(t, server.URL), tokens: tokens}
}

// customerToken issues a role=customer token for customerID with the shared
// secret, exactly as the function does.
func (server customerAuthServer) customerToken(t *testing.T, customerID string) string {
	t.Helper()
	issued, err := server.tokens.Generate(customerID, token.RoleCustomer)
	require.NoError(t, err)
	return issued
}

// signRaw signs arbitrary claims with HS256 — for tokens the API must refuse.
func signRaw(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return signed
}

func errorCodeOf(t *testing.T, resp *http.Response) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decodeBody(t, resp, &body)
	return body.Error.Code
}

// AC6: missing role, unknown role, expired, foreign signature → 401.
func TestCustomerAuthRejectsInvalidTokens(t *testing.T) {
	server := newCustomerAuthServer(t)
	createdCustomer := insertActiveCustomer(t, server.url, server.pool)
	now := time.Now()

	cases := map[string]string{
		"no role": signRaw(t, customerAuthSecret, jwt.MapClaims{
			"sub": createdCustomer.ID, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		}),
		"unknown role": signRaw(t, customerAuthSecret, jwt.MapClaims{
			"sub": createdCustomer.ID, "role": "mechanic", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		}),
		"expired": signRaw(t, customerAuthSecret, jwt.MapClaims{
			"sub": createdCustomer.ID, "role": "customer", "iat": now.Add(-2 * time.Hour).Unix(), "exp": now.Add(-time.Hour).Unix(),
		}),
		"other secret": signRaw(t, "some-other-secret-of-enough-length", jwt.MapClaims{
			"sub": createdCustomer.ID, "role": "customer", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		}),
	}
	for name, bearer := range cases {
		t.Run(name, func(t *testing.T) {
			for _, path := range []string{"/api/v1/customer/me", "/api/v1/service-orders"} {
				resp := doAuthJSON(t, http.MethodGet, server.url+path, nil, bearer)
				assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, path)
				assert.Equal(t, "UNAUTHORIZED", errorCodeOf(t, resp), path)
			}
		})
	}
}

// AC7: a customer token on administrative routes → 403 FORBIDDEN.
func TestCustomerTokenForbiddenOnAdministrativeRoutes(t *testing.T) {
	server := newCustomerAuthServer(t)
	createdCustomer := insertActiveCustomer(t, server.url, server.pool)
	bearer := server.customerToken(t, createdCustomer.ID)

	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodGet, "/api/v1/customers/" + createdCustomer.ID},
		{http.MethodGet, "/api/v1/service-orders"},
		{http.MethodPost, "/api/v1/service-orders"},
	} {
		resp := doAuthJSON(t, route.method, server.url+route.path, nil, bearer)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode, route.path)
		assert.Equal(t, "FORBIDDEN", errorCodeOf(t, resp), route.path)
	}
}

// AC8: an admin token on the customer routes → 403.
func TestAdminTokenForbiddenOnCustomerRoutes(t *testing.T) {
	server := newCustomerAuthServer(t)

	for _, path := range []string{"/api/v1/customer/me", "/api/v1/customer/me/service-orders"} {
		resp := doAuthJSON(t, http.MethodGet, server.url+path, nil, server.adminToken)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode, path)
		assert.Equal(t, "FORBIDDEN", errorCodeOf(t, resp), path)
	}
}

// AC9: a token signed outside the API with the shared secret (as the function
// signs it) is accepted, and /customer/me returns the token's customer.
func TestCustomerMeAcceptsFunctionIssuedToken(t *testing.T) {
	server := newCustomerAuthServer(t)
	createdCustomer := insertActiveCustomer(t, server.url, server.pool)
	now := time.Now()
	bearer := signRaw(t, customerAuthSecret, jwt.MapClaims{
		"sub": createdCustomer.ID, "role": "customer", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})

	resp := doAuthJSON(t, http.MethodGet, server.url+"/api/v1/customer/me", nil, bearer)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var me customer.Response
	decodeBody(t, resp, &me)
	assert.Equal(t, createdCustomer.ID, me.ID)
	assert.Equal(t, createdCustomer.Document, me.Document)
}

// A customer token whose subject no longer exists is a 401, like a bad token.
func TestCustomerMeUnknownSubjectIs401(t *testing.T) {
	server := newCustomerAuthServer(t)
	bearer := server.customerToken(t, "00000000-0000-0000-0000-00000000dead")

	resp := doAuthJSON(t, http.MethodGet, server.url+"/api/v1/customer/me", nil, bearer)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

// AC10 + AC11: the listing holds only the token customer's orders; another
// customer's order is 404 on detail, approve and reject, with no side effect.
func TestCustomerServiceOrdersAreScopedToTheToken(t *testing.T) {
	server := newCustomerAuthServer(t)
	mine := createOrderWithSentQuote(t, server.url, server.pool, server.adminToken)
	theirs := createOrderWithSentQuote(t, server.url, server.pool, server.adminToken)
	bearer := server.customerToken(t, mine.Customer.ID)

	resp := doAuthJSON(t, http.MethodGet, server.url+"/api/v1/customer/me/service-orders", nil, bearer)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var list struct {
		Data []struct {
			ID       string `json:"id"`
			Customer struct {
				ID string `json:"id"`
			} `json:"customer"`
		} `json:"data"`
		Total int `json:"total"`
	}
	decodeBody(t, resp, &list)
	require.Len(t, list.Data, 1)
	assert.Equal(t, 1, list.Total)
	assert.Equal(t, mine.ID, list.Data[0].ID)
	assert.Equal(t, mine.Customer.ID, list.Data[0].Customer.ID)

	for _, path := range []string{"/" + mine.ID, "/" + strconv.FormatInt(mine.Code, 10)} {
		resp = doAuthJSON(t, http.MethodGet, server.url+"/api/v1/customer/me/service-orders"+path, nil, bearer)
		assert.Equal(t, http.StatusOK, resp.StatusCode, path)
	}

	base := server.url + "/api/v1/customer/me/service-orders/"
	for _, path := range []string{
		theirs.ID, strconv.FormatInt(theirs.Code, 10), "not-an-id",
	} {
		resp = doAuthJSON(t, http.MethodGet, base+path, nil, bearer)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode, path)
	}
	for _, action := range []string{"approve", "reject"} {
		resp = doAuthJSON(t, http.MethodPost, base+theirs.ID+"/quote/"+action, nil, bearer)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode, action)
	}

	var status string
	require.NoError(t, server.pool.QueryRow(context.Background(),
		`SELECT status FROM service_orders WHERE id = $1`, theirs.ID).Scan(&status))
	assert.Equal(t, "AWAITING_APPROVAL", status, "another customer's order must be untouched")
}

// AC12: approving one's own sent quote has the tracking channel's effect.
func TestCustomerApprovesOwnQuote(t *testing.T) {
	server := newCustomerAuthServer(t)
	order := createOrderWithSentQuote(t, server.url, server.pool, server.adminToken)
	bearer := server.customerToken(t, order.Customer.ID)

	resp := doAuthJSON(t, http.MethodPost, server.url+"/api/v1/customer/me/service-orders/"+order.ID+"/quote/approve", nil, bearer)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var decided struct {
		Code        int64  `json:"code"`
		QuoteStatus string `json:"quoteStatus"`
		OrderStatus string `json:"orderStatus"`
	}
	decodeBody(t, resp, &decided)
	assert.Equal(t, order.Code, decided.Code)
	assert.Equal(t, "APPROVED", decided.QuoteStatus)
	assert.Equal(t, "IN_PROGRESS", decided.OrderStatus)

	var status, event string
	ctx := context.Background()
	require.NoError(t, server.pool.QueryRow(ctx, `SELECT status FROM service_orders WHERE id = $1`, order.ID).Scan(&status))
	assert.Equal(t, "IN_PROGRESS", status)
	require.NoError(t, server.pool.QueryRow(ctx,
		`SELECT event FROM service_order_history WHERE service_order_id = $1 AND new_status = 'IN_PROGRESS'`, order.ID).Scan(&event))
	assert.Equal(t, "approval", event)

	// A second decision is refused like on the tracking channel.
	resp = doAuthJSON(t, http.MethodPost, server.url+"/api/v1/customer/me/service-orders/"+order.ID+"/quote/reject", nil, bearer)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}

// AC13: the administrative login still issues a token /auth/me accepts.
func TestAdministrativeLoginStillWorks(t *testing.T) {
	server := newCustomerAuthServer(t)

	resp := doAuthJSON(t, http.MethodGet, server.url+"/api/v1/auth/me", nil, server.adminToken)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
