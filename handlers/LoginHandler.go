package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
)

type Account struct {
	Username string `json:"username"`
	Password string `json:"password"`
	User     string `json:"user"`
	Pass     string `json:"pass"`
}

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func Login_Attempt(w http.ResponseWriter, r *http.Request) {
	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}

	acc := Account{}

	err = json.NewDecoder(r.Body).Decode(&acc)
	if err != nil {
		fmt.Println(err)
		return
	}

	if acc.Username == "" {
		acc.Username = acc.User
	}

	if acc.Password == "" {
		acc.Password = acc.Pass
	}

	if acc.Username == "" || acc.Password == "" {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{
			Code:    400,
			Message: "Username or Password Empty",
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

	var usernameFromDatabase, passwordFromDatabase, role string
	row := db.QueryRow(`SELECT USER, PASS, ROLE FROM login_account WHERE USER = ?`, acc.Username)
	err = row.Scan(&usernameFromDatabase, &passwordFromDatabase, &role)
	if err != nil {
		fmt.Println(err)
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{
			Code:    401,
			Message: "Wrong Username or Password",
		}
		jsonData, _ := json.Marshal(res)
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)
		return
	}

	if acc.Password != passwordFromDatabase {
		res := struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{
			Code:    401,
			Message: "Wrong Username or Password",
		}
		jsonData, _ := json.Marshal(res)
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)
		return
	}

	token, err := GenerateJWT(usernameFromDatabase, role)
	if err != nil {
		fmt.Println(err)
		return
	}

	res := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Token   string `json:"token"`
	}{
		Code:    200,
		Message: "Login Success",
		Token:   token,
	}
	jsonData, err := json.Marshal(res)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func GenerateJWT(userID string, role string) (string, error) {
	var jwtKey = []byte(os.Getenv("JWT_KEY"))
	expirationTime := time.Now().Add(15 * time.Minute)

	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "UNKLAB-API",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(os.Getenv("JWT_KEY")), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
