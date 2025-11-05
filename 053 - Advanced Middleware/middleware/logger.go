package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler {
	// controler := func(w http.ResponseWriter, r *http.Request) {

	// }

	// handler := http.HandlerFunc(controler)

	// return handler

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pre-processing logic: Logging the request method and URL
		// method := r.Method
		// url := r.URL.String()
		// println("Received request:", method, url)

		start:= time.Now()
		// log.Println("ami middleware: age print hobo")

	     next.ServeHTTP(w, r)
		// log.Println("ami middleware: pore print hobo")

		 log.Println(r.Method, r.URL.Path, time.Since(start))

	})

}
