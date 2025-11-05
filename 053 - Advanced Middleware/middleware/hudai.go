package middleware

import "net/http"

func Hudai(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pre-processing logic: Logging the request method and URL
		println("Hudai Middleware: Before calling next handler")
		next.ServeHTTP(w, r)
		// println("Hudai Middleware: After calling next handler")
	})
}
