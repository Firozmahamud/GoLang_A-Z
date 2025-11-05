package cmd

import (
	"ecommerce/global_router"
	"ecommerce/handlers"
	"fmt"
	"net/http"
)

func Serve() {
	// fmt.Println("welcome to Home Page")
	mux := http.NewServeMux()
	// mux.HandleFunc("/home",homeHandler)
	// mux.Handle("GET /about", http.HandlerFunc(aboutHandler))

	// mux.Handle("GET /home", http.HandlerFunc(homeHandler))
	// mux.HandleFunc("/",homeHandler)
	// mux.Handle("GET /", http.HandlerFunc(homeHandler))
	// mux.HandleFunc("/products",getproducts)
	mux.Handle("GET /products", http.HandlerFunc(handlers.Getproducts))
	// mux.Handle("GET /products",CorsMiddleware(http.HandlerFunc(getproducts)))
	// mux.Handle("OPTIONS /products",CorsMiddleware(http.HandlerFunc(getproducts)))
	// mux.Handle("OPTIONS /products",http.HandlerFunc(getproducts))
	// mux.HandleFunc("/create-products",createproduct)
	mux.Handle("POST /create-products", http.HandlerFunc(handlers.Createproduct))

	// mux.Handle("GET /product/{id}", http.HandlerFunc(handlers.Createproduct))
	mux.Handle("GET /products/{productID}", http.HandlerFunc(handlers.GetProductById))
	// mux.Handle("OPTIONS /create-products",http.HandlerFunc(createproduct))

	// fmt.Println("server started at port 3000")
	port := ":8080"
	fmt.Println("🚀 Server is running at http://localhost" + port)

	globalRouter := global_router.GlobalRouter(mux)

	err := http.ListenAndServe(port, globalRouter)
	if err != nil {
		fmt.Println("Server not started ", err)
	}

}
