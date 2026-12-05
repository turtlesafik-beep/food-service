package orders

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) (*Handler, *Service) {
	t.Helper()

	service := newTestService(t)
	return &Handler{Service: service}, service
}

func marshalOrderRequest(t *testing.T, request CreateOrderRequest) []byte {
	t.Helper()

	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal order request: %v", err)
	}
	return body
}

func TestCreateOrderRejectsOversizedBodies(t *testing.T) {
	tests := []struct {
		name       string
		body       func(t *testing.T, dishID int64) string
		wantStatus int
	}{
		{
			name: "invalid json over limit",
			body: func(t *testing.T, dishID int64) string {
				return strings.Repeat("a", MaxOrderRequestBytes+1)
			},
			wantStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name: "valid json followed by whitespace over limit",
			body: func(t *testing.T, dishID int64) string {
				payload := marshalOrderRequest(t, CreateOrderRequest{
					CustomerName:  "Иван",
					CustomerPhone: "+5491112345678",
					Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
				})
				return string(payload) + strings.Repeat(" ", MaxOrderRequestBytes)
			},
			wantStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name: "valid json followed by another json value",
			body: func(t *testing.T, dishID int64) string {
				payload := marshalOrderRequest(t, CreateOrderRequest{
					CustomerName:  "Иван",
					CustomerPhone: "+5491112345678",
					Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
				})
				return string(payload) + `{"extra":true}`
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, service := newTestHandler(t)
			dishID := seedDishForOrder(t, service, "Борщ", 300)

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/orders",
				strings.NewReader(test.body(t, dishID)),
			)
			recorder := httptest.NewRecorder()

			handler.CreateOrder(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %q", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
				t.Fatalf("orders after rejected body = %d, want 0", got)
			}
		})
	}
}

func TestCreateOrderRejectsValidationLimitErrors(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*CreateOrderRequest)
		wantError string
	}{
		{
			name: "name over limit",
			mutate: func(request *CreateOrderRequest) {
				request.CustomerName = strings.Repeat("я", MaxCustomerNameLength+1)
			},
			wantError: "customer name is too long",
		},
		{
			name: "items over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items = make([]OrderItemInput, MaxOrderItems+1)
				for index := range request.Items {
					request.Items[index] = OrderItemInput{
						DishID:   int64(index + 1),
						Quantity: 1,
					}
				}
			},
			wantError: "order contains too many items",
		},
		{
			name: "quantity over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items[0].Quantity = MaxItemQuantity + 1
			},
			wantError: "quantity exceeds maximum",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, service := newTestHandler(t)
			dishID := seedDishForOrder(t, service, "Борщ", 300)

			orderRequest := CreateOrderRequest{
				CustomerName:  "Иван",
				CustomerPhone: "+5491112345678",
				Buyer:         BuyerSelf,
				Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
			}
			test.mutate(&orderRequest)

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/orders",
				strings.NewReader(string(marshalOrderRequest(t, orderRequest))),
			)
			recorder := httptest.NewRecorder()

			handler.CreateOrder(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if got := strings.TrimSpace(recorder.Body.String()); got != test.wantError {
				t.Fatalf("body = %q, want %q", got, test.wantError)
			}
			if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
				t.Fatalf("orders after validation error = %d, want 0", got)
			}
		})
	}
}

func TestCreateOrderStillAcceptsValidRequest(t *testing.T) {
	handler, service := newTestHandler(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/orders",
		strings.NewReader(string(marshalOrderRequest(t, CreateOrderRequest{
			CustomerName:  "Иван",
			CustomerPhone: "+54 9 11 1234-5678",
			Buyer:         BuyerCompany,
			Items:         []OrderItemInput{{DishID: dishID, Quantity: 2}},
		}))),
	)
	recorder := httptest.NewRecorder()

	handler.CreateOrder(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusCreated, recorder.Body.String())
	}

	var result CreateOrderResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode created order: %v", err)
	}
	if result.OrderID <= 0 || result.Token == "" {
		t.Fatalf("created order = %#v, want ID and token", result)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 1 {
		t.Fatalf("orders after valid request = %d, want 1", got)
	}
}

func TestUpdateIngredientCheckMarksSharedOrderState(t *testing.T) {
	handler, service := newTestHandler(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	request := httptest.NewRequest(
		http.MethodPut,
		"/api/orders/"+result.Token+"/ingredients/checked",
		strings.NewReader(`{"name":"Ингредиент Борщ","unit":"g","checked":true}`),
	)
	request.SetPathValue("token", result.Token)
	recorder := httptest.NewRecorder()

	handler.UpdateIngredientCheck(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusNoContent, recorder.Body.String())
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if len(order.Ingredients) != 1 || !order.Ingredients[0].Checked {
		t.Fatalf("ingredients after API update = %#v, want checked ingredient", order.Ingredients)
	}
}

func TestUpdateOrderCommentUpdatesPublicOrder(t *testing.T) {
	handler, service := newTestHandler(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	body, err := json.Marshal(UpdateOrderCommentRequest{Comment: "  Без лука и чеснока  "})
	if err != nil {
		t.Fatalf("marshal comment request: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPut,
		"/api/orders/"+result.Token+"/comment",
		strings.NewReader(string(body)),
	)
	request.SetPathValue("token", result.Token)
	recorder := httptest.NewRecorder()

	handler.UpdateOrderComment(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusNoContent, recorder.Body.String())
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if order.Comment != "Без лука и чеснока" {
		t.Fatalf("comment after API update = %q, want trimmed text", order.Comment)
	}
}

func TestUpdateOrderCommentRejectsLongText(t *testing.T) {
	handler, service := newTestHandler(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	body, err := json.Marshal(UpdateOrderCommentRequest{
		Comment: strings.Repeat("я", MaxCommentLength+1),
	})
	if err != nil {
		t.Fatalf("marshal comment request: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPut,
		"/api/orders/"+result.Token+"/comment",
		strings.NewReader(string(body)),
	)
	request.SetPathValue("token", result.Token)
	recorder := httptest.NewRecorder()

	handler.UpdateOrderComment(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if order.Comment != "Без лука" {
		t.Fatalf("comment after rejected update = %q, want unchanged", order.Comment)
	}
}

func TestUpdateOrderCommentRejectsUnknownOrder(t *testing.T) {
	handler, _ := newTestHandler(t)

	request := httptest.NewRequest(
		http.MethodPut,
		"/api/orders/missing-token/comment",
		strings.NewReader(`{"comment":"test"}`),
	)
	request.SetPathValue("token", "missing-token")
	recorder := httptest.NewRecorder()

	handler.UpdateOrderComment(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusNotFound, recorder.Body.String())
	}
}

func TestUpdateIngredientCheckRejectsUnknownIngredient(t *testing.T) {
	handler, service := newTestHandler(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	request := httptest.NewRequest(
		http.MethodPut,
		"/api/orders/"+result.Token+"/ingredients/checked",
		strings.NewReader(`{"name":"Нет такого","unit":"g","checked":true}`),
	)
	request.SetPathValue("token", result.Token)
	recorder := httptest.NewRecorder()

	handler.UpdateIngredientCheck(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusNotFound, recorder.Body.String())
	}
}
