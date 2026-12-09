package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go-delivery-system/internal/model"
	"go-delivery-system/internal/repository"
)

type OrderHandler struct{ Store repository.Orders }

func (h *OrderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		orders, err := h.Store.List()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Não foi possível listar os pedidos")
			return
		}
		writeJSON(w, http.StatusOK, orders)
	case http.MethodPost:
		var input model.Order
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		input.Customer = strings.TrimSpace(input.Customer)
		input.Address = strings.TrimSpace(input.Address)
		input.DeliveryPerson = strings.TrimSpace(input.DeliveryPerson)
		input.PaymentMethod = strings.ToLower(strings.TrimSpace(input.PaymentMethod))
		input.PaymentStatus = strings.ToLower(strings.TrimSpace(input.PaymentStatus))
		if input.PaymentMethod == "" {
			input.PaymentMethod = "cash"
		}
		if input.PaymentStatus == "" {
			input.PaymentStatus = "pending"
		}
		if input.AmountCents < 0 || input.AmountCents > 100000000 {
			writeError(w, http.StatusBadRequest, "Valor do pedido inválido")
			return
		}
		if input.PaymentMethod != "cash" && input.PaymentMethod != "card" && input.PaymentMethod != "online" {
			writeError(w, http.StatusBadRequest, "Método de pagamento inválido")
			return
		}
		if input.PaymentStatus != "pending" && input.PaymentStatus != "paid" && input.PaymentStatus != "refunded" {
			writeError(w, http.StatusBadRequest, "Estado do pagamento inválido")
			return
		}
		if input.Customer == "" || input.Address == "" {
			writeError(w, http.StatusBadRequest, "Informe o nome do cliente e o endereço")
			return
		}
		created, err := h.Store.Create(input)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Não foi possível guardar o pedido")
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}

func (h *OrderHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPatch {
		w.Header().Set("Allow", "PATCH")
		writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))
	if input.Status != "pending" && input.Status != "in_progress" && input.Status != "delivered" && input.Status != "cancelled" {
		writeError(w, http.StatusBadRequest, "Estado inválido")
		return
	}
	updated, err := h.Store.UpdateStatus(id, input.Status)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Pedido não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Não foi possível atualizar o pedido")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *OrderHandler) UpdatePayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPatch {
		w.Header().Set("Allow", "PATCH")
		writeError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var input struct {
		PaymentStatus string `json:"payment_status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	input.PaymentStatus = strings.ToLower(strings.TrimSpace(input.PaymentStatus))
	if input.PaymentStatus != "pending" && input.PaymentStatus != "paid" && input.PaymentStatus != "refunded" {
		writeError(w, http.StatusBadRequest, "Estado do pagamento inválido")
		return
	}
	updated, err := h.Store.UpdatePayment(id, input.PaymentStatus)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Pedido não encontrado")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Não foi possível atualizar o pagamento")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
