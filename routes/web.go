package routes

import (
	"MID/handlers"
	"MID/middlewares"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.Login_Attempt)
	http.HandleFunc("/change_password", middlewares.Authorization(handlers.ChangePassword))
	http.HandleFunc("/users_list", middlewares.Authorization(handlers.GetUsers))

	http.ListenAndServe(":8080", nil)
}
