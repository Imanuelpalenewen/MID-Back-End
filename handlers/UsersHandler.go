package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	Username string `json:"username"`
	Fname    string `json:"fname"`
	Lname    string `json:"lname"`
	Email    string `json:"email"`
	DOB      string `json:"dob"`
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	tokenString := r.Header.Get("Authorization")
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		return
	}

	claim, err := ValidateToken(tokenString)
	if err != nil {
		fmt.Println(err)
		return
	}

	if claim.Role != "Admin" {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{
			Code:    401,
			Message: "Unauthorized",
		}
		jsonData, err := json.Marshal(res)
		if err != nil {
			fmt.Println(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)
		return
	}

	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := db.Query(`SELECT USERNAME, FNAME, LNAME, EMAIL_ADDR, DOB FROM users`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Close()

	var users []User
	for res.Next() {
		var user User
		err = res.Scan(&user.Username, &user.Fname, &user.Lname, &user.Email, &user.DOB)
		if err != nil {
			fmt.Println(err)
			return
		}

		users = append(users, user)
	}

	jsonData, err := json.Marshal(users)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
