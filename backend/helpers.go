package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"

	"fluxstore/types"
)

var v = validator.New()

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respond(w, status, types.APIResponse{Success: false, Error: msg})
}

func decodeJSON(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func validate(s interface{}) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}

	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		msgs := make([]string, 0, len(valErrs))
		for _, e := range valErrs {
			msgs = append(msgs, fieldError(e))
		}
		return errors.New(strings.Join(msgs, "; "))
	}
	return err
}

func fieldError(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return e.Field() + " is required"
	case "email":
		return e.Field() + " must be a valid email"
	case "min":
		return e.Field() + " must be at least " + e.Param() + " characters"
	case "gt":
		return e.Field() + " must be greater than " + e.Param()
	case "gte":
		return e.Field() + " must be greater than or equal to " + e.Param()
	case "oneof":
		return e.Field() + " must be one of: " + e.Param()
	case "uuid":
		return e.Field() + " must be a valid UUID"
	default:
		return e.Field() + " failed validation: " + e.Tag()
	}
}

func isDuplicateKeyError(err error) bool {
	return strings.Contains(err.Error(), "duplicate key") ||
		strings.Contains(err.Error(), "unique constraint")
}

// marshalCart / unmarshalCart are thin wrappers so cache.go
// doesn't need to import encoding/json directly.
type cartType = types.Cart

func marshalCart(c *cartType) ([]byte, error) {
	return json.Marshal(c)
}

func unmarshalCart(data []byte) (*cartType, error) {
	var c cartType
	return &c, json.Unmarshal(data, &c)
}
