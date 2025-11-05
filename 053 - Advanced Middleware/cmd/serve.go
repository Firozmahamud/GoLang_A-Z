package cmd

import (
	"ecommerce/global_router"
	"ecommerce/handlers"
	"ecommerce/middleware"
	"fmt"
	"net/http"
)

func Serve() {
	// fmt.Println("welcome to Home Page")
	manager:= middleware.NewManager()
	manager.Use(middleware.Logger,middleware.Hudai)

	mux := http.NewServeMux()

	initRouter(mux, manager)

	// fmt.Println("server started at port 3000")
	port := ":8080"
	fmt.Println("🚀 Server is running at http://localhost" + port)

	globalRouter := global_router.GlobalRouter(mux)

	err := http.ListenAndServe(port, globalRouter)
	if err != nil {
		fmt.Println("Server not started ", err)
	}

}
