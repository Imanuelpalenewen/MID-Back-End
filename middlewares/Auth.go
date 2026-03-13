package middlewares

import (
	"MID/handlers"
	"encoding/json"
	"fmt"
	"net/http"
)

func Authorization(route http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if len(tokenString) <= 7 || tokenString[:7] != "Bearer " {
			handlersUnauthorized(w, "Invalid Token Format")
			return
		}

		tokenString = tokenString[7:]
		_, err := handlers.ValidateToken(tokenString)
		if err != nil {
			handlersUnauthorized(w, "Invalid or Expired Token")
			return
		}

		route.ServeHTTP(w, r)
	}
}

func handlersUnauthorized(w http.ResponseWriter, message string) {
	res := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    401,
		Message: message,
	}
	jsonData, err := json.Marshal(res)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
