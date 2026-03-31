package orderhttp

import (
	"net/http"

	"github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/httputil"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

type Handler struct {
	uc orderuc.UseCase
}

func NewHandler(uc orderuc.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", h.Create)
	mux.HandleFunc("GET /orders/{id}", h.GetByID)
	mux.HandleFunc("GET /orders", h.List)
	mux.HandleFunc("PATCH /orders/{id}/status", h.UpdateStatus)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := httputil.Bind(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	order, err := h.uc.Create(r.Context(), req.toDTO())
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	httputil.JSON(w, http.StatusCreated, toResponse(order))
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := httputil.ParseInt64PathValue(r, "id")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	order, err := h.uc.GetByID(r.Context(), id)
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, toResponse(order))
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := httputil.ParseIntQuery(r, "limit")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	offset, err := httputil.ParseIntQuery(r, "offset")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	orders, err := h.uc.List(r.Context(), orderuc.ListOrders{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	items := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		items = append(items, toResponse(order))
	}

	httputil.JSON(w, http.StatusOK, ListOrdersResponse{Items: items})
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := httputil.ParseInt64PathValue(r, "id")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	var req UpdateStatusRequest
	if err := httputil.Bind(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	order, err := h.uc.UpdateStatus(r.Context(), req.toDTO(id))
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, toResponse(order))
}
