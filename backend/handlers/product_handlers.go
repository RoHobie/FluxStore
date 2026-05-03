package handlers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"fluxstore/db"
	"fluxstore/types"
)

func HandleListProducts(w http.ResponseWriter, r *http.Request) {
	filter := parseProductFilter(r)
	cacheKey := fmt.Sprintf("products:list:%s", buildCacheKey(r.URL.Query()))

	// Try cache first
	if cached, err := getFromCache(r.Context(), cacheKey); err == nil {
		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("Content-Type", "application/json")
		w.Write(cached)
		return
	}

	countQuery, countArgs := db.BuildCountQuery(filter.CategoryID, filter.MinPrice, filter.MaxPrice, filter.Search)
	var total int
	if err := db.Pool.QueryRow(r.Context(), countQuery, countArgs...).Scan(&total); err != nil {
		respondError(w, http.StatusInternalServerError, "could not count products")
		return
	}

	query, args := db.BuildProductListQuery(
		filter.CategoryID, filter.MinPrice, filter.MaxPrice,
		filter.Search, filter.Page, filter.Limit,
	)

	rows, err := db.Pool.Query(r.Context(), query, args...)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not fetch products")
		return
	}
	defer rows.Close()

	products := []types.Product{}
	for rows.Next() {
		var p types.Product
		var catID *int
		var catName, catSlug *string
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock,
			&p.CategoryID, &p.CreatedAt,
			&catID, &catName, &catSlug,
		)
		if err != nil {
			continue
		}
		if catID != nil {
			p.Category = &types.Category{ID: *catID, Name: *catName, Slug: *catSlug}
		}
		products = append(products, p)
	}

	result := types.PaginatedProducts{
		Products: products,
		Total:    total,
		Page:     filter.Page,
		Limit:    filter.Limit,
		Pages:    int(math.Ceil(float64(total) / float64(filter.Limit))),
	}

	resp := types.APIResponse{Success: true, Data: result}
	respBytes, _ := json.Marshal(resp)

	// Cache for 60s
	setInCache(r.Context(), cacheKey, respBytes, 60*time.Second)

	w.Header().Set("X-Cache", "MISS")
	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes)
}

func HandleGetProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	cacheKey := "products:single:" + id

	if cached, err := getFromCache(r.Context(), cacheKey); err == nil {
		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("Content-Type", "application/json")
		w.Write(cached)
		return
	}

	var p types.Product
	var catID *int
	var catName, catSlug *string

	err := db.Pool.QueryRow(r.Context(), db.QueryGetProductByID, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock,
		&p.CategoryID, &p.CreatedAt,
		&catID, &catName, &catSlug,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	if catID != nil {
		p.Category = &types.Category{ID: *catID, Name: *catName, Slug: *catSlug}
	}

	resp := types.APIResponse{Success: true, Data: p}
	respBytes, _ := json.Marshal(resp)
	setInCache(r.Context(), cacheKey, respBytes, 5*time.Minute)

	w.Header().Set("X-Cache", "MISS")
	w.Header().Set("Content-Type", "application/json")
	w.Write(respBytes)
}

func HandleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req types.CreateProductRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := ValidateReg(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var p types.Product
	err := db.Pool.QueryRow(r.Context(), db.QueryCreateProduct,
		req.Name, req.Description, req.Price, req.Stock, req.CategoryID,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CategoryID, &p.CreatedAt)
	if err != nil {
		logError("create product", err)
		respondError(w, http.StatusInternalServerError, "could not create product")
		return
	}

	// Bust list cache
	bustCacheByPattern(r.Context(), "products:list:*")

	respond(w, http.StatusCreated, types.APIResponse{Success: true, Data: p})
}

func HandleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req types.UpdateProductRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Fetch existing
	var p types.Product
	err := db.Pool.QueryRow(r.Context(), db.QueryGetProductByID, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock,
		&p.CategoryID, &p.CreatedAt, new(*int), new(*string), new(*string),
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "product not found")
		return
	}

	// Apply partial updates
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.Stock != nil {
		p.Stock = *req.Stock
	}
	if req.CategoryID != nil {
		p.CategoryID = req.CategoryID
	}

	_, err = db.Pool.Exec(r.Context(),
		`UPDATE products SET name=$1, description=$2, price=$3, stock=$4, category_id=$5 WHERE id=$6`,
		p.Name, p.Description, p.Price, p.Stock, p.CategoryID, id,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not update product")
		return
	}

	bustCacheByPattern(r.Context(), "products:*")

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: p})
}

func HandleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	_, err := db.Pool.Exec(r.Context(), db.QueryDeleteProduct, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not delete product")
		return
	}

	bustCacheByPattern(r.Context(), "products:*")
	respond(w, http.StatusOK, types.APIResponse{Success: true, Message: "product deleted"})
}

func parseProductFilter(r *http.Request) types.ProductFilter {
	q := r.URL.Query()
	f := types.ProductFilter{Page: 1, Limit: 20}

	if v := q.Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			f.Page = n
		}
	}
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			f.Limit = n
		}
	}
	if v := q.Get("category_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.CategoryID = &n
		}
	}
	if v := q.Get("min_price"); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.MinPrice = &n
		}
	}
	if v := q.Get("max_price"); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.MaxPrice = &n
		}
	}
	f.Search = q.Get("search")
	return f
}
