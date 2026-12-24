package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"automotive-workshop-api/internal/features/service-order/domain"
	"automotive-workshop-api/internal/shared/apierror"
	"automotive-workshop-api/internal/shared/middleware"
)

// RegisterCustomerRoutes registers the service order routes a customer reaches
// with the token issued by the CPF/CNPJ authentication function
// (specs/cpf-authentication/ BR11, BR13, ADR-001). requireCustomer must accept
// only role=customer tokens. The customer is always the token's subject —
// never a path or query parameter — and an order of another customer is
// answered exactly like one that does not exist (404).
func RegisterCustomerRoutes(mux *http.ServeMux, useCases UseCases, requireCustomer func(http.Handler) http.Handler) {
	handler := &serviceOrderHandler{useCases: useCases}
	route := func(h http.HandlerFunc) http.Handler {
		return observe(useCases.Signals, requireCustomer(h))
	}

	mux.Handle("GET /api/v1/customer/me/service-orders", route(handler.listOwn))
	mux.Handle("GET /api/v1/customer/me/service-orders/{id}", route(handler.getOwn))
	mux.Handle("POST /api/v1/customer/me/service-orders/{id}/quote/approve", route(handler.approveOwnQuote))
	mux.Handle("POST /api/v1/customer/me/service-orders/{id}/quote/reject", route(handler.rejectOwnQuote))
}

// customerFromToken reads the authenticated customer's id. A subject that is
// not a UUID cannot be a customer: 401, like a missing token.
func customerFromToken(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	subject, ok := middleware.UserID(r.Context())
	if ok {
		if id, err := uuid.Parse(subject); err == nil {
			return id, true
		}
	}
	apierror.Write(w, apierror.Unauthorized("UNAUTHORIZED", "missing authentication"))
	return uuid.UUID{}, false
}

// listOwn handles GET /api/v1/customer/me/service-orders: every order of the
// authenticated customer, any status, most recent first, in the same
// data/page/pageSize/total/totalPages envelope as the administrative listing.
func (handler *serviceOrderHandler) listOwn(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerFromToken(w, r)
	if !ok {
		return
	}
	page := parseIntParam(r, "page", defaultPage)
	if page < 1 {
		page = defaultPage
	}
	pageSize := parseIntParam(r, "pageSize", defaultPageSize)
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	items, total, err := handler.useCases.Queries.ListForCustomer(r.Context(), customerID, page, pageSize)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toListResponse(items, page, pageSize, total))
}

// getOwn handles GET /api/v1/customer/me/service-orders/{id}; {id} is the
// order's UUID or its sequential code, like the administrative detail route.
func (handler *serviceOrderHandler) getOwn(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerFromToken(w, r)
	if !ok {
		return
	}
	rawID := r.PathValue("id")

	if id, err := uuid.Parse(rawID); err == nil {
		detail, err := handler.useCases.Queries.GetDetailForCustomer(r.Context(), customerID, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, toDetailResponse(detail))
		return
	}

	code, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		apierror.Write(w, apierror.NotFound("service order not found"))
		return
	}
	detail, err := handler.useCases.Queries.GetDetailByCodeForCustomer(r.Context(), customerID, code)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDetailResponse(detail))
}

// approveOwnQuote handles POST /api/v1/customer/me/service-orders/{id}/quote/approve.
func (handler *serviceOrderHandler) approveOwnQuote(w http.ResponseWriter, r *http.Request) {
	handler.decideOwnQuote(w, r, domain.QuoteStatusApproved)
}

// rejectOwnQuote handles POST /api/v1/customer/me/service-orders/{id}/quote/reject.
func (handler *serviceOrderHandler) rejectOwnQuote(w http.ResponseWriter, r *http.Request) {
	handler.decideOwnQuote(w, r, domain.QuoteStatusRejected)
}

// decideOwnQuote is the shared body of approve/reject. {id} is the order's
// UUID (the listing returns it); the response is the same reduced projection
// the tracking-token channel returns.
func (handler *serviceOrderHandler) decideOwnQuote(w http.ResponseWriter, r *http.Request, decision domain.QuoteStatus) {
	customerID, ok := customerFromToken(w, r)
	if !ok {
		return
	}
	orderID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		apierror.Write(w, apierror.NotFound("service order not found"))
		return
	}

	order, quote, err := handler.useCases.Quotes.DecideQuoteForCustomer(r.Context(), customerID, orderID, decision)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toQuoteDecisionResponse(order, quote))
}
