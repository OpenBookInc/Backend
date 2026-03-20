package handler

import (
	"net/http"

	"github.com/openbook/app-server/internal/respond"
)

func Health(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, map[string]string{"status": "ok"})
}
