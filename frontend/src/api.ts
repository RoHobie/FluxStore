export interface Product {
  id: string;
  name: string;
  description: string;
  price: number;
  stock: number;
  category_id?: number;
  created_at: string;
}

export interface APIResponse<T = any> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}

export interface PaginatedProducts {
  products: Product[];
  total: number;
  page: number;
  limit: number;
  pages: number;
}

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  created_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface Order {
  id: string;
  user_id: string;
  status: string;
  total: number;
  created_at: string;
}

export interface CartItem {
  product_id: string;
  name: string;
  price: number;
  quantity: number;
}

export interface Cart {
  user_id: string;
  items: CartItem[] | null;
  total: number;
}

async function request<T>(endpoint: string, options: RequestInit = {}): Promise<APIResponse<T>> {
  const token = localStorage.getItem('token');
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(endpoint, {
    ...options,
    headers: {
      ...headers,
      ...options.headers,
    },
  });

  const data = await res.json();
  return data;
}

export const api = {
  // Public
  getProducts: () => request<PaginatedProducts>('/api/v1/products'),
  getProduct: (id: string) => request<Product>(`/api/v1/products/${id}`),
  
  // Auth
  login: (credentials: any) => request<AuthResponse>('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify(credentials),
  }),
  register: (data: any) => request<AuthResponse>('/api/v1/auth/register', {
    method: 'POST',
    body: JSON.stringify(data),
  }),

  // Cart
  getCart: () => request<Cart>('/api/v1/cart'),
  addToCart: (data: {product_id: string, quantity: number}) => request<Cart>('/api/v1/cart', { 
    method: 'POST', body: JSON.stringify(data) 
  }),
  updateCartItem: (productId: string, data: {quantity: number}) => request<Cart>(`/api/v1/cart/${productId}`, { 
    method: 'PUT', body: JSON.stringify(data) 
  }),
  removeFromCart: (productId: string) => request<Cart>(`/api/v1/cart/${productId}`, { method: 'DELETE' }),
  clearCart: () => request<Cart>('/api/v1/cart', { method: 'DELETE' }),

  // Orders
  createOrder: () => request<Order>('/api/v1/orders', { method: 'POST' }),
  getOrders: () => request<Order[]>('/api/v1/orders'),
  getOrder: (id: string) => request<Order>(`/api/v1/orders/${id}`),

  // Admin
  createProduct: (data: any) => request<Product>('/api/v1/products', { 
    method: 'POST', body: JSON.stringify(data) 
  }),
  updateProduct: (id: string, data: any) => request<Product>(`/api/v1/products/${id}`, { 
    method: 'PUT', body: JSON.stringify(data) 
  }),
  deleteProduct: (id: string) => request<any>(`/api/v1/products/${id}`, { method: 'DELETE' }),
  adminGetOrders: () => request<Order[]>('/api/v1/admin/orders'),
  adminUpdateOrder: (id: string, status: string) => request<Order>(`/api/v1/admin/orders/${id}/status`, { 
    method: 'PUT', body: JSON.stringify({status}) 
  })
};
