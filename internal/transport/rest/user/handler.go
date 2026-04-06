package userhttp

import (
	"net/http"

	"github.com/JBYERNAR/go-clean-architecture-example/internal/transport/rest/httputil"
	useruc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/user"
)

type Handler struct {
	uc useruc.UseCase
}

func NewHandler(uc useruc.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /users", h.Create)
	mux.HandleFunc("GET /users/{id}", h.GetByID)
	mux.HandleFunc("GET /users", h.List)
	mux.HandleFunc("PUT /users/{id}", h.Update)
	mux.HandleFunc("DELETE /users/{id}", h.Delete)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := httputil.Bind(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	dto, err := req.toDTO()
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	user, err := h.uc.Create(r.Context(), dto)
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	httputil.JSON(w, http.StatusCreated, toResponse(user))
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := httputil.ParseInt64PathValue(r, "id")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	user, err := h.uc.GetByID(r.Context(), id)
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, toResponse(user))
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

	users, err := h.uc.List(r.Context(), useruc.ListUsers{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	items := make([]UserResponse, 0, len(users))
	for _, user := range users {
		items = append(items, toResponse(user))
	}

	httputil.JSON(w, http.StatusOK, ListUsersResponse{Items: items})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httputil.ParseInt64PathValue(r, "id")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	var req UpdateRequest
	if err := httputil.Bind(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	dto, err := req.toDTO()
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	user, err := h.uc.Update(r.Context(), id, dto)
	if err != nil {
		httputil.MapError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, toResponse(user))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httputil.ParseInt64PathValue(r, "id")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.uc.Delete(r.Context(), id); err != nil {
		httputil.MapError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
