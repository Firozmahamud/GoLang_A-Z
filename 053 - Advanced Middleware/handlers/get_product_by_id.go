package handlers

import (
	"ecommerce/database"
	"ecommerce/utility"
	"net/http"
	"strconv"
)

func GetProductById(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("productID")

	pId, err := strconv.Atoi(productID)

	if err != nil {
		http.Error(w, "Invalid ID please give a valid id", 400)
		return
	}
	//idx=> index
	for _, product := range database.ProductList {
		// log.Println(idx,product)
		// log.Println("product-id : ", id)
		if product.ID == pId {
			utility.SendData(w, product, 200)
			return

		}
	}

	utility.SendData(w, "data not found ", 404)
}
