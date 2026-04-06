package httputil

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	domainuser "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/user"
)

type errorResponse struct {
	Error string `json:"error"`
}

func Bind(r *http.Request, dst any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is required")
		}
		return fmt.Errorf("decode request body: %w", err)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func JSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func Error(w http.ResponseWriter, statusCode int, err error) {
	JSON(w, statusCode, errorResponse{Error: err.Error()})
}

func MapError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domainorder.ErrNotFound):
		Error(w, http.StatusNotFound, err)
	case errors.Is(err, domainorder.ErrInvalidTransition):
		Error(w, http.StatusConflict, err)
	case errors.Is(err, domainorder.ErrInvalidData):
		Error(w, http.StatusBadRequest, err)
	case errors.Is(err, domainuser.ErrNotFound):
		Error(w, http.StatusNotFound, err)
	case errors.Is(err, domainuser.ErrAlreadyExists):
		Error(w, http.StatusConflict, err)
	case errors.Is(err, domainuser.ErrInvalidData):
		Error(w, http.StatusBadRequest, err)
	default:
		Error(w, http.StatusInternalServerError, errors.New("internal server error"))
	}
}

func ParseInt64PathValue(r *http.Request, name string) (int64, error) {
	rawValue := r.PathValue(name)
	value, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}

	return value, nil
}

func ParseIntQuery(r *http.Request, name string) (int, error) {
	rawValue := r.URL.Query().Get(name)
	if rawValue == "" {
		return 0, nil
	}

	value, err := strconv.Atoi(rawValue)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer", name)
	}

	return value, nil
}
