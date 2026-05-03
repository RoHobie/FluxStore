package handlers

import (
	"net/http"

	"fluxstore/db"
	"fluxstore/types"
)

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	dbOk := db.Pool.Ping(r.Context()) == nil
	redisOk := pingRedis(r.Context())

	status := "ok"
	code := http.StatusOK
	if !dbOk || !redisOk {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	respond(w, code, types.APIResponse{
		Success: dbOk && redisOk,
		Data: map[string]interface{}{
			"status": status,
			"db":     dbOk,
			"redis":  redisOk,
		},
	})
}
