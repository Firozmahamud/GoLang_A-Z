package handlers

import (
"net/http"
"ecommerce/database"
"ecommerce/utility"

)


func Getproducts(w http.ResponseWriter, r *http.Request) {
	// handleCors(w)

	// if r.Method == "OPTIONS"{
	// w.WriteHeader(200)
	// return
	// }
	utility.SendData(w, database.ProductList, 200)
}
