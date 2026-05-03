package handlers

import (
	"net/http"

	"fluxstore/db"
	"fluxstore/types"
)

func HandleListCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Pool.Query(r.Context(), db.QueryGetCategories)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not fetch categories")
		return
	}
	defer rows.Close()

	categories := []types.Category{}
	for rows.Next() {
		var c types.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug); err != nil {
			continue
		}
		categories = append(categories, c)
	}

	respond(w, http.StatusOK, types.APIResponse{Success: true, Data: categories})
}
