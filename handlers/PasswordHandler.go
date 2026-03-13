package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func ChangePassword(w http.ResponseWriter, r *http.Request) {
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

	body := struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}{}

	err = json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		fmt.Println(err)
		return
	}

	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}

	var currentPassword string
	row := db.QueryRow(`SELECT PASS FROM login_account WHERE USER = ?`, claim.UserID)
	err = row.Scan(&currentPassword)
	if err != nil {
		fmt.Println(err)
		return
	}

	if body.OldPassword != currentPassword {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{
			Code:    401,
			Message: "Old Password Is Wrong",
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

	stmt, err := db.Prepare(`UPDATE login_account SET PASS = ? WHERE USER = ?`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer stmt.Close()

	_, err = stmt.Exec(body.NewPassword, claim.UserID)
	if err != nil {
		fmt.Println(err)
		return
	}

	res := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    200,
		Message: "Password Updated",
	}
	jsonData, err := json.Marshal(res)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
