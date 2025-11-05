package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// 🏠 Home Handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Home Page")
}

// 🧱 Product Structure (fixed field names)
type Product struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"imageUrl"`
}

// Global Product List
var productList []Product

// 📤 GET /products
func getProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, firoz")

	if r.Method == "OPTIONS"{
		w.WriteHeader(200)
		return
	}
	

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method, use GET", http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(productList)
}

// 📥 POST /create-products
func createProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, firoz")
	w.Header().Set("Content-Type", "application/json")

	// Preflight request (OPTIONS)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only POST allowed
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method, use POST", http.StatusBadRequest)
		return
	}

	var newProduct Product
	err := json.NewDecoder(r.Body).Decode(&newProduct)
	if err != nil {
		fmt.Println("❌ Error decoding JSON:", err)
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	// Auto-generate ID
	newProduct.ID = len(productList) + 1
	productList = append(productList, newProduct)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(productList)
}

// 🚀 Main Function
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/home", homeHandler)
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/products", getProducts)
	mux.HandleFunc("/create-products", createProducts)

	port := ":8080"
	fmt.Println("🚀 Server running at http://localhost" + port)

	err := http.ListenAndServe(port, mux)
	if err != nil {
		fmt.Println("❌ Server not started:", err)
	}
}

// 🧩 Initial Products
func init() {
	p1 := Product{
		ID:          1,
		Title:       "Mango",
		Description: "I love mango",
		Price:       100,
		ImageURL:    "https://img.freepik.com/free-psd/delicious-mango-studio_23-2151843107.jpg?semt=ais_hybrid&w=740&q=80",
	}
	p2 := Product{
		ID:          2,
		Title:       "Banana",
		Description: "I love banana",
		Price:       10,
		ImageURL:    "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRjFLObiDonB4WFWj4-s3VZHUpxlKExOBlc2w&s",
	}
	p3 := Product{
		ID:          3,
		Title:       "Grape",
		Description: "I love grape",
		Price:       400,
		ImageURL:    "https://www.pngplay.com/wp-content/uploads/6/Large-Grape-Transparent-PNG.png",
	}
	p4 := Product{
		ID:          4,
		Title:       "Apple",
		Description: "I love apple",
		Price:       300,
		ImageURL:    "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRkzda-rJ_6HJq6sNvOYyVjOh48GjQFHJ83Wg&s",
	}
	p5 := Product{
		ID:          5,
		Title:       "Orange",
		Description: "I love orange",
		Price:       300,
		ImageURL:    "https://media.istockphoto.com/id/477836156/photo/orange-fruit-isolated-on-white.jpg?s=612x612&w=0&k=20&c=NQYciPqF0kRqnDMx7Vy96Qhtx2c37OiKPXtjMR3Oy-Y=",
	}
	p6 := Product{
		ID:          6,
		Title:       "Papaya",
		Description: "I love papaya",
		Price:       300,
		ImageURL:    "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRmAhNlcs7_SF7Bo6XbZLboTQ0xRg75P00OdQ&s",
	}

	productList = append(productList, p1, p2, p3, p4, p5, p6)
}
