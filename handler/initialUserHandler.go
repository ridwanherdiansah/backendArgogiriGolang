package handler

import (
	"encoding/json"
	"golang/service"
	"golang/utils"
	"net/http"
)

type Req struct {
	Identifier string `json:"identifier"`
}

func InitialUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSON(w, http.StatusMethodNotAllowed, map[string]any{
			"status":  false,
			"message": "Method tidak diijinkan",
		})
		return
	}

	// ambil identifier dari body
	var req Req
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSON(w, http.StatusBadRequest, map[string]any{
			"status":  false,
			"message": "Request body invalid",
		})
		return
	}

	// validasi identifier → dapat userID
	userID, err := utils.ValidateIdentifier(req.Identifier)
	if err != nil {
		JSON(w, http.StatusUnauthorized, map[string]any{
			"status":  false,
			"message": "Identifier tidak valid",
		})
		return
	}

	// ambil data user dari service
	user, err := service.InitialUser(userID)
	if err != nil {
		JSON(w, http.StatusInternalServerError, map[string]any{
			"status":  false,
			"message": "User tidak ditemukan",
		})
		return
	}

	// response JSON sukses
	JSON(w, http.StatusOK, map[string]any{
		"status": true,
		"data":   user,
	})
}
