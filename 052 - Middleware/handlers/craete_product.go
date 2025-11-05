package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"ecommerce/database"
	"ecommerce/utility"
)

func Createproduct(w http.ResponseWriter, r *http.Request) {

	// handleCors(w)
	// if r.Method == "OPTIONS"{
	// w.WriteHeader(200)
	// return
	// }

	//create a new instance of product
	var newProduct database.Product

	//decode the body data
	// err:= json.NewDecoder(r.Body).Decode(&newProduct)
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)

	if err != nil {
		fmt.Println("error in decoding", err)
		http.Error(w, "plz give me a valid Json", 400)
		return
	}

	newProduct.ID = len(database.ProductList) + 1
	//append the new product to product list
	database.ProductList = append(database.ProductList, newProduct)
	//return the updated product list

	// json.NewEncoder(w).Encode(productList)

	utility.SendData(w, newProduct, 201)
	// w.WriteHeader(201)
	// encoder:=json.NewEncoder(w)
	// encoder.Encode(newProduct)

}
