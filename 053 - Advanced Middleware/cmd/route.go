package cmd

import (
	"ecommerce/handlers"
	"ecommerce/middleware"
	"net/http"
)

func initRouter(mux *http.ServeMux, manager *middleware.Manager) {

	mux.Handle("GET /ok", manager.With(
		http.HandlerFunc(handlers.Test)))

	// mux.Handle("GET /firoz", middleware.Logger(http.HandlerFunc(handlers.Test)))

	mux.Handle("GET /firoz", manager.With(http.HandlerFunc(handlers.Test)))
	
	mux.Handle("GET /products", manager.With(http.HandlerFunc(handlers.Getproducts)))

	mux.Handle("POST /create-products",  manager.With (http.HandlerFunc(handlers.Createproduct)))

	mux.Handle("GET /products/{productID}",  manager.With(http.HandlerFunc(handlers.GetProductById)))
	

}
