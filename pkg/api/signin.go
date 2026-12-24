package api

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"os"
)

type SignInRequest struct {
	Password string `json:"password"`
}

type SignInResponse struct {
	Token string `json:"token"`
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)

		writeError(
			w,
			"Метод не поддерживается",
			http.StatusMethodNotAllowed,
		)
		return
	}

	var request SignInRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&request); err != nil {
		writeError(
			w,
			"Некорректный JSON",
			http.StatusBadRequest,
		)
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(
			w,
			"Некорректный JSON",
			http.StatusBadRequest,
		)
		return
	}

	password := os.Getenv("TODO_PASSWORD")

	if subtle.ConstantTimeCompare(
		[]byte(request.Password),
		[]byte(password),
	) != 1 {
		writeError(
			w,
			"Неверный пароль",
			http.StatusUnauthorized,
		)
		return
	}

	token, err := generateToken(password)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	writeJSON(
		w,
		SignInResponse{Token: token},
		http.StatusOK,
	)
}
