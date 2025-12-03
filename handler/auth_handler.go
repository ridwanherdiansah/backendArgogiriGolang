package handler

import (
	"encoding/json"
	"golang/service"
	"net/http"
)

// HANDLER REGISTRASI
func RegistrasiHandler(w http.ResponseWriter, r *http.Request) {

	// hanya POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	// validasi JSON
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Input tidak valid", http.StatusBadRequest)
		return
	}

	// panggil service
	userID, err := service.Registrasi(input.Name, input.Email, input.Password)
	if err != nil {

		// CEK: apakah email duplicate?
		if err.Error() == "EMAIL_EXISTS" {
			http.Error(w, "Email sudah terdaftar", http.StatusConflict)
			return // ← WAJIB
		}

		// error lain
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// response JSON sukses
	json.NewEncoder(w).Encode(map[string]any{
		"message": "Registrasi berhasil",
		"user_id": userID,
	})
}
