package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)
func homeHandler(w http.ResponseWriter,r *http.Request){
	fmt.Fprintln(w,"welcome to home page")
}

type product struct{
	ID 				int    `json:"id"`
	Title			string `json:"title"`
	Description 	string `json:"description"`
	Price 			float64 `json:"price"`
	ImgURL	 		string  `json:"imageUrl"`
}

//decliering a empty slice

var productList []product

// getproducts
func getproducts(w http.ResponseWriter, r *http.Request){
	handleCors(w)
	preflightRequest(w, r)
	

	// fmt.Fprintln(w, "all product list")
	//check the method
	// if r.Method != http.MethodGet
	if r.Method != "GET"{ //r.method = post,put,patch,delete
		http.Error(w, "give a valid get request", 400)
		return
	}
	// json.NewEncoder(w).Encode(productList)
	// encoder:=json.NewEncoder(w)
	// encoder.Encode(productList)

    sendData(w,productList,200)
}

func createproduct(w http.ResponseWriter, r *http.Request){

	handleCors(w)
	preflightRequest(w, r)

	if r.Method != "POST"{ //r.method = get,put,patch,delete
		http.Error(w, "Plz give a valid POST request", 400)
		return
	}

	//create a new instance of product
	var newProduct product
	//decode the body data
	// err:= json.NewDecoder(r.Body).Decode(&newProduct)
	decoder:= json.NewDecoder(r.Body)
	err:= decoder.Decode(&newProduct)
	
	if err!=nil{
		fmt.Println("error in decoding", err)
		http.Error( w, "plz give me a valid Json",400)
		return
	}

	newProduct.ID= len(productList)+1
	//append the new product to product list
	productList= append(productList,newProduct)
	//return the updated product list	

	// json.NewEncoder(w).Encode(productList)

    sendData(w,newProduct,201)
	// w.WriteHeader(201)
	// encoder:=json.NewEncoder(w)
	// encoder.Encode(newProduct)

}
func preflightRequest(w http.ResponseWriter, r *http.Request){
	if r.Method == "OPTIONS"{
		w.WriteHeader(200)
	}
}
func handleCors(w http.ResponseWriter){
	w.Header().Set("Access-Control-Allow-Origin","*")
	w.Header().Set("Access-Control-Allow-Methods","GET, POST, PUT, PATCH, DELETE")
	w.Header().Set("Access-Control-Allow-Headers","Content-Type, firoz")
	w.Header().Set("Content-Type","application/json")

}

func sendData(w http.ResponseWriter, data interface{}, statusCode int){
	w.WriteHeader(statusCode)
	encoder:=json.NewEncoder(w)
	encoder.Encode(data)

}
func main() {
	// fmt.Println("welcome to Home Page")
	mux:= http.NewServeMux()
	mux.HandleFunc("/home",homeHandler)
	mux.HandleFunc("/",homeHandler)
    mux.HandleFunc("/products",getproducts)
    mux.HandleFunc("/create-products",createproduct)

	// fmt.Println("server started at port 3000")
	port:= ":8080"
	fmt.Println("🚀 Server is running at http://localhost" + port)
	
	err:= http.ListenAndServe(port,mux)
	if (err!=nil){
		fmt.Println("Server not started ", err)
	}

}

func init(){
	Prd1 := product{
	ID : 1,
	Title : "Mango",
	Description :"i love mango",
	Price : 100,
	ImgURL:"https://img.freepik.com/free-psd/delicious-mango-studio_23-2151843107.jpg?semt=ais_hybrid&w=740&q=80",
	}

	Prd2 := product{
	ID : 2,
	Title : "Banana",
	Description :"i love Banana",
	Price : 10,
	ImgURL:"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRjFLObiDonB4WFWj4-s3VZHUpxlKExOBlc2w&s",
	}

	Prd3 := product{
	ID : 3,
	Title : "Grape",
	Description :"i love Grape",
	Price : 400,
	ImgURL:"https://www.pngplay.com/wp-content/uploads/6/Large-Grape-Transparent-PNG.png",
	}

	// Prd4 := product{
	// ID : 4,
	// Title : "Apple",
	// Description :"i love Apple",
	// Price : 300,
	// ImgURL:"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRkzda-rJ_6HJq6sNvOYyVjOh48GjQFHJ83Wg&s",
	// }

	// Prd5 := product{
	// ID : 5,
	// Title : "Orange",
	// Description :"i love Orange",
	// Price : 300,
	// ImgURL :"https://media.istockphoto.com/id/477836156/photo/orange-fruit-isolated-on-white.jpg?s=612x612&w=0&k=20&c=NQYciPqF0kRqnDMx7Vy96Qhtx2c37OiKPXtjMR3Oy-Y=",
	// }
	// Prd6 := product{
	// ID : 6,
	// Title : "papaya",
	// Description :"i love papa",
	// Price : 300,
	// ImgURL :"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRmAhNlcs7_SF7Bo6XbZLboTQ0xRg75P00OdQ&s",
	// }


	productList = append(productList,Prd1)
	productList = append(productList,Prd2)
	productList = append(productList,Prd3)
	// productList = append(productList,Prd4)
	// productList = append(productList,Prd5)
	// productList = append(productList,Prd6)
}