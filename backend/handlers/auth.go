package handlers

import (
	"net/http"

	"fluxstore/db"
	"fluxstore/types"
)

// Auth helpers (will be called from main package functions)
var (
	HashPassword   func(string) (string, error)
	CheckPassword  func(string, string) bool
	GenerateToken  func(types.User) (string, error)
	ValidateReg    func(any) error
	IsDuplicateErr func(error) bool
)

func HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req types.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := ValidateReg(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	hashed, err := HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	var user types.User
	err = db.Pool.QueryRow(r.Context(), db.QueryCreateUser,
		req.Email, hashed, req.Name, types.RoleCustomer,
	).Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.CreatedAt)
	if err != nil {
		if IsDuplicateErr(err) {
			respondError(w, http.StatusConflict, "email already registered")
			return
		}
		logError("create user", err)
		respondError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	token, err := GenerateToken(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not generate token")
		return
	}

	respond(w, http.StatusCreated, types.APIResponse{
		Success: true,
		Data:    types.AuthResponse{Token: token, User: user},
	})
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req types.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var user types.User
	err := db.Pool.QueryRow(r.Context(), db.QueryGetUserByEmail, req.Email).
		Scan(&user.ID, &user.Email, &user.Password, &user.Name, &user.Role, &user.CreatedAt)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if !CheckPassword(req.Password, user.Password) {
		respondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, err := GenerateToken(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not generate token")
		return
	}

	respond(w, http.StatusOK, types.APIResponse{
		Success: true,
		Data:    types.AuthResponse{Token: token, User: user},
	})
}
