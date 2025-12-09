package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"golang/utils"
	"io"
	"net/http"
)

type ReqBody struct {
	Identifier string `json:"identifier"`
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// baca body
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Unauthorized: identifier missing", http.StatusUnauthorized)
			return
		}

		// reset body agar bisa dibaca lagi di handler
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// decode body untuk ambil identifier
		var body ReqBody
		if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&body); err != nil {
			http.Error(w, "Unauthorized: identifier missing", http.StatusUnauthorized)
			return
		}

		if body.Identifier == "" {
			http.Error(w, "Unauthorized: identifier missing", http.StatusUnauthorized)
			return
		}

		// validasi identifier
		userID, err := utils.ValidateIdentifier(body.Identifier)
		if err != nil {
			http.Error(w, "Unauthorized: identifier invalid", http.StatusUnauthorized)
			return
		}

		// simpan userID di context agar handler bisa pakai
		ctx := context.WithValue(r.Context(), "userID", userID)

		// teruskan request ke handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
