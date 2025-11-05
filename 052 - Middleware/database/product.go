package database

//decliering a empty slice

var ProductList []Product

// Product struct to represent a product

type Product struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgURL      string  `json:"imageUrl"`
}

func init() {
	Prd1 := Product{
		ID:          1,
		Title:       "Mango",
		Description: "i love mango",
		Price:       100,
		ImgURL:      "https://img.freepik.com/free-psd/delicious-mango-studio_23-2151843107.jpg?semt=ais_hybrid&w=740&q=80",
	}

	Prd2 := Product{
		ID:          2,
		Title:       "Banana",
		Description: "i love Banana",
		Price:       10,
		ImgURL:      "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRjFLObiDonB4WFWj4-s3VZHUpxlKExOBlc2w&s",
	}

	Prd3 := Product{
		ID:          3,
		Title:       "Grape",
		Description: "i love Grape",
		Price:       400,
		ImgURL:      "https://www.pngplay.com/wp-content/uploads/6/Large-Grape-Transparent-PNG.png",
	}

	Prd4 := Product{
	ID : 4,
	Title : "Apple",
	Description :"i love Apple",
	Price : 300,
	ImgURL:"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRkzda-rJ_6HJq6sNvOYyVjOh48GjQFHJ83Wg&s",
	}

	Prd5 := Product{
	ID : 5,
	Title : "Orange",
	Description :"i love Orange",
	Price : 300,
	ImgURL :"https://media.istockphoto.com/id/477836156/photo/orange-fruit-isolated-on-white.jpg?s=612x612&w=0&k=20&c=NQYciPqF0kRqnDMx7Vy96Qhtx2c37OiKPXtjMR3Oy-Y=",
	}
	Prd6 := Product{
	ID : 6,
	Title : "papaya",
	Description :"i love papa",
	Price : 300,
	ImgURL :"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRmAhNlcs7_SF7Bo6XbZLboTQ0xRg75P00OdQ&s",
	}

	ProductList = append(ProductList, Prd1)
	ProductList = append(ProductList, Prd2)
	ProductList = append(ProductList, Prd3)
	ProductList = append(ProductList,Prd4)
	ProductList = append(ProductList,Prd5)
	ProductList = append(ProductList,Prd6)
}
