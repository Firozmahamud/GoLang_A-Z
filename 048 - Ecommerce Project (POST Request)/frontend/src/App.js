import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import HomePage from './pages/HomePage';
import NotFoundPage from './pages/NotFoundPage.js'; 
import SingleProductPage from './pages/SingleProductPage';
import './styles/App.css';

function App() {
  return (
    <Router>
      <div className="App">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/product/:productId" element={<SingleProductPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </div>
    </Router>
  );
}

export default App;

// import { useEffect, useState } from "react";

// function App() {
//   const [products, setProducts] = useState([]);
//   const [formData, setFormData] = useState({
//     title: "",
//     description: "",
//     price: "",
//     imageUrl: "",
//   });

//   // 🟢 Backend থেকে products load
//   const loadProducts = async () => {
//     const res = await fetch("http://localhost:8080/products");
//     const data = await res.json();
//     setProducts(data);
//   };

//   useEffect(() => {
//     loadProducts();
//   }, []);

//   // 🟢 Form change handle
//   const handleChange = (e) => {
//     setFormData({
//       ...formData,
//       [e.target.name]: e.target.value,
//     });
//   };

//   // 🟢 Submit form → backend POST
//   const handleSubmit = async (e) => {
//     e.preventDefault();
//     const res = await fetch("http://localhost:8080/create-products", {
//       method: "POST",
//       headers: { "Content-Type": "application/json" },
//       body: JSON.stringify({
//         title: formData.title,
//         description: formData.description,
//         price: parseFloat(formData.price),
//         imageUrl: formData.imageUrl,
//       }),
//     });

//     if (res.ok) {
//       setFormData({ title: "", description: "", price: "", imageUrl: "" });
//       loadProducts(); // 🔄 নতুন লিস্ট রিলোড করবে
//     } else {
//       alert("Product add failed");
//     }
//   };

//   return (
//     <div style={{ padding: 20 }}>
//       <h2>📦 Product List</h2>

//       {/* Product Add Form */}
//       <form onSubmit={handleSubmit} style={{ marginBottom: 20 }}>
//         <input
//           name="title"
//           placeholder="Title"
//           value={formData.title}
//           onChange={handleChange}
//         />
//         <input
//           name="description"
//           placeholder="Description"
//           value={formData.description}
//           onChange={handleChange}
//         />
//         <input
//           name="price"
//           placeholder="Price"
//           type="number"
//           value={formData.price}
//           onChange={handleChange}
//         />
//         <input
//           name="imageUrl"
//           placeholder="Image URL"
//           value={formData.imageUrl}
//           onChange={handleChange}
//         />
//         <button type="submit">Add Product</button>
//       </form>

//       {/* Product List */}
//       <div style={{ display: "flex", flexWrap: "wrap", gap: 20 }}>
//         {products.map((p) => (
//           <div
//             key={p.id}
//             style={{
//               border: "1px solid gray",
//               borderRadius: 8,
//               padding: 10,
//               width: 200,
//             }}
//           >
//             <img
//               src={p.imageUrl}
//               alt={p.title}
//               style={{ width: "100%", height: 120, objectFit: "cover" }}
//             />
//             <h4>{p.title}</h4>
//             <p>{p.description}</p>
//             <strong>৳{p.price}</strong>
//           </div>
//         ))}
//       </div>
//     </div>
//   );
// }

// export default App;

