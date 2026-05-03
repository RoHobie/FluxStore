package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"fluxstore/db"
	"fluxstore/types"
)

func HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())

	cart, err := getCart(r.Context(), claims.UserID)
	if err != nil || len(cart.Items) == 0 {
		respondError(w, http.StatusBadRequest, "cart is empty")
		return
	}

	// Transactional checkout
	tx, err := db.Pool.Begin(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback(r.Context())

	// Deduct stock for all items (fail fast if any item is out of stock)
	for _, item := range cart.Items {
		var remaining int
		err := tx.QueryRow(r.Context(), db.QueryDeductStock, item.Quantity, item.ProductID).Scan(&remaining)
		if err != nil {
			respondError(w, http.StatusConflict, fmt.Sprintf("insufficient stock for product %s", item.Name))
			return
		}
	}

	// Create order
	var order types.Order
	err = tx.QueryRow(r.Context(), db.QueryCreateOrder, claims.UserID, cart.Total).
		Scan(&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not create order")
		return
	}

	// Insert order items
	for _, item := range cart.Items {
		_, err := tx.Exec(r.Context(), db.QueryCreateOrderItem,
			order.ID, item.ProductID, item.Quantity, item.Price,
		)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "could not save order items")
			return
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		respondError(w, http.StatusInternalServerError, "could not commit order")
		return
	}

	// Clear cart only after successful commit
	deleteCart(r.Context(), claims.UserID)

	order.Items = cartItemsToOrderItems(order.ID, cart.Items)
	respond(w, http.StatusCreated, types.APIResponse{Success: true, Data: order})
}

func HandleGetMyOrders(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())

	rows, err := db.Pool.Query(r.Context(), db.QueryGetOrdersByUser, claims.UserID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not fetch orders")
		return
	}
	defer rows.Close()

	orders := []types.Order{}
	for rows.Next() {
		var o types.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt); err != nil {
			continue
		}
		orders = append(orders, o)
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: orders})
}

func HandleGetOrder(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())
	id := chi.URLParam(r, "id")

	var order types.Order
	err := db.Pool.QueryRow(r.Context(), db.QueryGetOrderByID, id).
		Scan(&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "order not found")
		return
	}

	// Customers can only see their own orders
	if claims.Role == types.RoleCustomer && order.UserID != claims.UserID {
		respondError(w, http.StatusForbidden, "forbidden")
		return
	}

	rows, err := db.Pool.Query(r.Context(), db.QueryGetOrderItems, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item types.OrderItem
			rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.UnitPrice)
			order.Items = append(order.Items, item)
		}
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: order})
}

func HandleAdminListOrders(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit := 20
	offset := (page - 1) * limit

	rows, err := db.Pool.Query(r.Context(), db.QueryGetAllOrders, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not fetch orders")
		return
	}
	defer rows.Close()

	orders := []types.Order{}
	for rows.Next() {
		var o types.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt); err != nil {
			continue
		}
		orders = append(orders, o)
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: orders})
}

func HandleUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req types.UpdateOrderStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := ValidateReg(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var order types.Order
	err := db.Pool.QueryRow(r.Context(), db.QueryUpdateOrderStatus, req.Status, id).
		Scan(&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "order not found")
		return
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: order})
}

func cartItemsToOrderItems(orderID string, items []types.CartItem) []types.OrderItem {
	result := make([]types.OrderItem, len(items))
	for i, item := range items {
		result[i] = types.OrderItem{
			OrderID:   orderID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.Price,
		}
	}
	return result
}
