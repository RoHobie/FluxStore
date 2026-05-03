import { Routes, Route } from 'react-router-dom';
import { Layout } from './components/Layout';

// Public
import { Home } from './pages/public/Home';
import { ProductDetail } from './pages/public/ProductDetail';
import { Login } from './pages/public/Login';
import { Register } from './pages/public/Register';

// Customer
import { Cart } from './pages/customer/Cart';
import { Orders } from './pages/customer/Orders';

// Admin
import { Dashboard } from './pages/admin/Dashboard';
import { ManageProducts } from './pages/admin/Products';
import { ManageOrders } from './pages/admin/Orders';

function App() {
  return (
    <Layout>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/products/:id" element={<ProductDetail />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        
        <Route path="/cart" element={<Cart />} />
        <Route path="/orders" element={<Orders />} />

        <Route path="/admin" element={<Dashboard />} />
        <Route path="/admin/products" element={<ManageProducts />} />
        <Route path="/admin/orders" element={<ManageOrders />} />
      </Routes>
    </Layout>
  );
}

export default App;
