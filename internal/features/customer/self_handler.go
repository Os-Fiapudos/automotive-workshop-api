package customer

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"automotive-workshop-api/internal/shared/apierror"
	"automotive-workshop-api/internal/shared/middleware"
)

// RegisterSelfRoutes registers the routes a customer reaches with the token
// issued by the CPF/CNPJ authentication function
// (specs/cpf-authentication/ BR11, ADR-001). requireCustomer must accept only
// role=customer tokens; the customer is always the token's subject, never a
// path parameter, so a customer can only ever read their own record.
func RegisterSelfRoutes(mux *http.ServeMux, service *CustomerService, requireCustomer func(http.Handler) http.Handler) {
	handler := &customerHandler{service: service}
	mux.Handle("GET /api/v1/customer/me", requireCustomer(http.HandlerFunc(handler.me)))
}

// me handles GET /api/v1/customer/me. A subject that is not a UUID or no
// longer matches a customer is answered as 401, the same way
// GET /api/v1/auth/me treats a token whose user no longer exists.
func (handler *customerHandler) me(w http.ResponseWriter, r *http.Request) {
	id, ok := authenticatedCustomerID(r)
	if !ok {
		apierror.Write(w, apierror.Unauthorized("UNAUTHORIZED", "missing authentication"))
		return
	}

	customer, err := handler.service.Get(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		apierror.Write(w, apierror.Unauthorized("UNAUTHORIZED", "invalid credentials"))
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toResponse(customer))
}

// authenticatedCustomerID reads the customer id RequireAuth injected.
func authenticatedCustomerID(r *http.Request) (uuid.UUID, bool) {
	subject, ok := middleware.UserID(r.Context())
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(subject)
	if err != nil {
		return uuid.UUID{}, false
	}
	return id, true
}
