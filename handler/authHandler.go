package handler

import (
	"encoding/json"
	"errors"
	"golang/service"
	"net/http"
)

// HANDLER REGISTRASI
func RegistrasiHandler(w http.ResponseWriter, r *http.Request) {

	// hanya POST
	if r.Method != http.MethodPost {
		JSON(w, http.StatusMethodNotAllowed, map[string]any{
			"status":  false,
			"message": "Method tidak di ijinkan",
		})
		return
	}

	// validasi JSON
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		JSON(w, http.StatusBadRequest, map[string]any{
			"status":  false,
			"message": "Input tidak valid",
		})
		return
	}

	// panggil service
	err := service.Registrasi(input.Name, input.Email, input.Password)
	if err != nil {

		// CEK: email duplicate
		if errors.Is(err, service.ErrEmailExists) {
			JSON(w, http.StatusConflict, map[string]any{
				"status":  false,
				"message": "Email sudah terdaftar",
			})
			return
		}

		// ERROR LAIN
		JSON(w, http.StatusInternalServerError, map[string]any{
			"status":  false,
			"message": "Server Error",
		})
		return
	}

	// response JSON sukses
	JSON(w, http.StatusOK, map[string]any{
		"status":  true,
		"message": "Registrasi berhasil",
	})
}

// HANDLER LOGIN
func LoginHandler(w http.ResponseWriter, r *http.Request) {

	// hanya POST
	if r.Method != http.MethodPost {
		JSON(w, http.StatusMethodNotAllowed, map[string]any{
			"status":  false,
			"message": "Method tidak di ijinkan",
		})
		return
	}

	// validasi JSON
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		JSON(w, http.StatusBadRequest, map[string]any{
			"status":  false,
			"message": "Input tidak valid",
		})
		return
	}

	// panggil service
	identifier, err := service.Login(input.Email, input.Password)
	if err != nil {

		// 🔍 cek tipe error untuk status code yang tepat
		switch err.Error() {
		case "email tidak ditemukan":
			JSON(w, http.StatusNotFound, map[string]any{
				"status":  false,
				"message": "email tidak di temukan",
			})
			return
		case "password salah":
			JSON(w, http.StatusUnauthorized, map[string]any{
				"status":  false,
				"message": "password salah",
			})
			return
		default:
			JSON(w, http.StatusInternalServerError, map[string]any{
				"status":  false,
				"message": "server error",
			})
			return
		}
	}

	// response JSON sukses
	JSON(w, http.StatusOK, map[string]any{
		"status":     true,
		"message":    "login berhasil",
		"identifier": identifier,
	})
}
