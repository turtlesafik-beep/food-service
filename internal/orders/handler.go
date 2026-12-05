package orders

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	Service *Service
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// Read the whole body so a valid JSON value followed by extra data still
	// counts towards the limit and cannot be accepted.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxOrderRequestBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "request body is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var request CreateOrderRequest
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.Service.CreateOrder(request)
	if err != nil {
		if errors.Is(err, ErrTemporarilyUnavailable) {
			// The order was rolled back and can be retried safely. Keep the
			// customer message generic and let logs retain the real cause.
			log.Printf("orders API: create order temporarily unavailable: %v", err)
			w.Header().Set("Retry-After", "2")
			http.Error(w, "order service is temporarily busy", http.StatusServiceUnavailable)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	if token == "" {
		http.Error(w, "Order token is required", http.StatusBadRequest)
		return
	}

	order, err := h.Service.GetOrder(token)
	if err != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(order)
}

func (h *Handler) UpdateIngredientCheck(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		http.Error(w, "Order token is required", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "request body is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var request UpdateIngredientCheckRequest
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = h.Service.SetIngredientChecked(token, request.Name, request.Unit, request.Checked)
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) || errors.Is(err, ErrIngredientNotFound) {
			http.Error(w, "Order ingredient not found", http.StatusNotFound)
			return
		}

		log.Printf("orders API: update ingredient check: %v", err)
		http.Error(w, "Failed to update ingredient check", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateOrderComment(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		http.Error(w, "Order token is required", http.StatusBadRequest)
		return
	}

	// A comment is limited to 1000 characters, but JSON escaping can make the
	// encoded body a little larger. 8 KiB leaves room for that while still
	// keeping the endpoint body tightly bounded.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<10))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "request body is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var request UpdateOrderCommentRequest
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = h.Service.SetOrderComment(token, request.Comment)
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			http.Error(w, "Order not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrCommentTooLong) {
			http.Error(w, ErrCommentTooLong.Error(), http.StatusBadRequest)
			return
		}

		log.Printf("orders API: update order comment: %v", err)
		http.Error(w, "Failed to update order comment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	limit := 10
	offset := 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed <= 0 || parsed > 100 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
		offset = parsed
	}

	orders, err := h.Service.GetOrders(limit, offset, r.URL.Query().Get("q"))
	if err != nil {
		http.Error(w, "Failed to get orders", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(orders)
}

func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	if err := h.Service.DeleteOrder(id); err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			http.Error(w, "Order not found", http.StatusNotFound)
			return
		}

		log.Printf("orders API error: %v", err)
		http.Error(w, "Failed to delete order", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ExportOrders(w http.ResponseWriter, r *http.Request) {
	start, end, err := parseExportPeriod(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	workbook, err := h.Service.ExportOrdersExcel(start, end)
	if err != nil {
		log.Printf("orders export error: %v", err)
		http.Error(w, "Failed to export orders", http.StatusInternalServerError)
		return
	}

	filename := ExportFileName(start, end)

	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(workbook); err != nil {
		log.Printf("orders export write error: %v", err)
	}
}

func parseExportPeriod(r *http.Request) (time.Time, time.Time, error) {
	startValue := r.URL.Query().Get("start_date")
	endValue := r.URL.Query().Get("end_date")

	if startValue == "" || endValue == "" {
		return time.Time{}, time.Time{}, errors.New("start_date and end_date are required")
	}

	start, err := time.Parse(exportDateLayout, startValue)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid start_date, expected YYYY-MM-DD")
	}

	end, err := time.Parse(exportDateLayout, endValue)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid end_date, expected YYYY-MM-DD")
	}

	if start.After(end) {
		return time.Time{}, time.Time{}, errors.New("start_date must not be after end_date")
	}

	return start, end, nil
}

func (h *Handler) GetAdminOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	order, err := h.Service.GetAdminOrder(id)
	if err != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(order)
}
