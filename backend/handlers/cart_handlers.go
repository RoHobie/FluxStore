package handlers

import (
	"fmt"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"

	"fluxstore/db"
	"fluxstore/types"
)

func HandleGetCart(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())
	cart, err := getCart(r.Context(), claims.UserID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not fetch cart")
		return
	}
	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: cart})
}

func HandleAddToCart(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())

	var req types.AddToCartRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := ValidateReg(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Verify product exists and has stock
	var p types.Product
	err := db.Pool.QueryRow(r.Context(), db.QueryGetProductByID, req.ProductID).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock,
		&p.CategoryID, &p.CreatedAt, new(*int), new(*string), new(*string),
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	if p.Stock < req.Quantity {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("only %d units available", p.Stock))
		return
	}

	cart, err := getCart(r.Context(), claims.UserID)
	if err != nil {
		cart = &types.Cart{UserID: claims.UserID, Items: []types.CartItem{}}
	}

	// Update or add item
	found := false
	for i, item := range cart.Items {
		if item.ProductID == req.ProductID {
			cart.Items[i].Quantity += req.Quantity
			found = true
			break
		}
	}
	if !found {
		cart.Items = append(cart.Items, types.CartItem{
			ProductID: p.ID,
			Name:      p.Name,
			Price:     p.Price,
			Quantity:  req.Quantity,
		})
	}

	cart.Total = calcCartTotal(cart.Items)

	if err := saveCart(r.Context(), claims.UserID, cart); err != nil {
		respondError(w, http.StatusInternalServerError, "could not save cart")
		return
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: cart})
}

func HandleUpdateCartItem(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())
	productID := chi.URLParam(r, "productID")

	var req types.UpdateCartItemRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cart, err := getCart(r.Context(), claims.UserID)
	if err != nil {
		respondError(w, http.StatusNotFound, "cart not found")
		return
	}

	found := false
	for i, item := range cart.Items {
		if item.ProductID == productID {
			cart.Items[i].Quantity = req.Quantity
			found = true
			break
		}
	}
	if !found {
		respondError(w, http.StatusNotFound, "item not in cart")
		return
	}

	cart.Total = calcCartTotal(cart.Items)
	if err := saveCart(r.Context(), claims.UserID, cart); err != nil {
		respondError(w, http.StatusInternalServerError, "could not update cart")
		return
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: cart})
}

func HandleRemoveFromCart(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())
	productID := chi.URLParam(r, "productID")

	cart, err := getCart(r.Context(), claims.UserID)
	if err != nil {
		respondError(w, http.StatusNotFound, "cart not found")
		return
	}

	newItems := []types.CartItem{}
	for _, item := range cart.Items {
		if item.ProductID != productID {
			newItems = append(newItems, item)
		}
	}
	cart.Items = newItems
	cart.Total = calcCartTotal(cart.Items)

	if err := saveCart(r.Context(), claims.UserID, cart); err != nil {
		respondError(w, http.StatusInternalServerError, "could not update cart")
		return
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: cart})
}

func HandleClearCart(w http.ResponseWriter, r *http.Request) {
	claims := claimsFromCtx(r.Context())
	if err := deleteCart(r.Context(), claims.UserID); err != nil {
		respondError(w, http.StatusInternalServerError, "could not clear cart")
		return
	}
	respond(w, http.StatusOK, types.APIResponse{Success: true, Message: "cart cleared"})
}

func calcCartTotal(items []types.CartItem) float64 {
	total := 0.0
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}
	return math.Round(total*100) / 100
}
