package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

type Product struct {
	ProductID int    `json:"product_id"`
	Product   string `json:"product"`
	Owner     string `json:"owner"`
}

func GetProducts(w http.ResponseWriter, r *http.Request) {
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

	res, err := db.Query(`SELECT PRODUCT_ID, PRODUCT, OWNER FROM products`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Close()

	var products []Product
	for res.Next() {
		var product Product
		err = res.Scan(&product.ProductID, &product.Product, &product.Owner)
		if err != nil {
			fmt.Println(err)
			return
		}

		products = append(products, product)
	}

	jsonData, err := json.Marshal(products)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
