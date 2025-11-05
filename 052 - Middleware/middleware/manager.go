package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler //signature

type Manager struct {
	globalMiddlewares []Middleware
}

func NewManager() *Manager {
	return &Manager{
		globalMiddlewares: make([]Middleware, 0),
	}

}

func (mngr *Manager) Use(middlewares ...Middleware){
	mngr.globalMiddlewares = append(mngr.globalMiddlewares, middlewares...)
	//its called builder pattern
}

// func (mnger *Manager) With(middlewares ...Middleware) Middleware {
// 	return func(next http.Handler) http.Handler {
// 		n := next
// 		//middlewares =[hudai,logger]// idx = hudai -0,logger-1	
// 		//middleware.Logger(http.HandlerFunc(handlers.Getproducts))
// 		for i := len(middlewares) - 1; i >= 0; i-- {
// 			//middleware := middlewares[i]
// 			// n = middleware(n)
// 			n = middlewares[i](n)
// 		}
// 		return n

// 	}
// }
func (mnger *Manager) With(next http.Handler, middlewares ...Middleware) http.Handler {

		n := next
		//middlewares =[hudai,logger]// idx = hudai -0,logger-1	
		//middleware.Logger(http.HandlerFunc(handlers.Getproducts))
		// for i := len(middlewares) - 1; i >= 0; i-- {
		// 	//middleware := middlewares[i]
		// 	// n = middleware(n)
		// 	n = middlewares[i](n)
		// }
		for _,middleware := range middlewares {
			// n = middlewares[middleware](n)
			n = middleware(n)
		}
		for _,globalMiddleware := range mnger.globalMiddlewares {
			// n = middlewares[middleware](n)
			n = globalMiddleware(n)
		}

		return n

	
}