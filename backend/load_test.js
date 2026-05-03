import http from "k6/http";
import { check, sleep } from "k6";
import { Trend, Rate, Counter } from "k6/metrics";

// ── Custom metrics ────────────────────────────────────────────────────────────
const cacheHits = new Counter("cache_hits");
const cacheMisses = new Counter("cache_misses");
const errorRate = new Rate("error_rate");

// ── Test config ───────────────────────────────────────────────────────────────
export const options = {
  scenarios: {
    // Scenario 1: Cached product listing (ramp to 200 VUs)
    product_listing: {
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "30s", target: 50 },
        { duration: "1m", target: 200 },
        { duration: "30s", target: 0 },
      ],
      tags: { scenario: "product_listing" },
    },
    // Scenario 2: Checkout flow (sustained 50 VUs)
    checkout: {
      executor: "constant-vus",
      vus: 50,
      duration: "2m",
      startTime: "2m10s", // after listing scenario
      tags: { scenario: "checkout" },
    },
  },
  thresholds: {
    http_req_duration: ["p(95)<200", "p(99)<500"],
    error_rate: ["rate<0.01"],
  },
};

const BASE = __ENV.BASE_URL || "http://localhost:8080";

// ── Shared state ──────────────────────────────────────────────────────────────
let authToken = "";
let productIDs = [];

export function setup() {
  // Register a test user
  const reg = http.post(
    `${BASE}/api/v1/auth/register`,
    JSON.stringify({
      email: `k6_${Date.now()}@test.com`,
      password: "testpass123",
      name: "K6 User",
    }),
    { headers: { "Content-Type": "application/json" } }
  );

  const token = reg.json("data.token");

  // Fetch product IDs for cart tests
  const prods = http.get(`${BASE}/api/v1/products?limit=10`);
  const ids = (prods.json("data.products") || []).map((p) => p.id);

  return { token, productIDs: ids };
}

// ── Product listing scenario ───────────────────────────────────────────────────
export default function (data) {
  // Hit product listing — tracks cache hit/miss via response header
  const res = http.get(`${BASE}/api/v1/products?page=1&limit=20`, {
    tags: { name: "list_products" },
  });

  check(res, {
    "products 200": (r) => r.status === 200,
    "has products array": (r) => r.json("data.products") !== undefined,
  });

  errorRate.add(res.status !== 200);

  const cacheStatus = res.headers["X-Cache"];
  if (cacheStatus === "HIT") cacheHits.add(1);
  else cacheMisses.add(1);

  sleep(0.5);
}

// ── Checkout scenario ─────────────────────────────────────────────────────────
export function checkout(data) {
  if (!data.token || data.productIDs.length === 0) return;

  const headers = {
    "Content-Type": "application/json",
    Authorization: `Bearer ${data.token}`,
  };

  const productID = data.productIDs[Math.floor(Math.random() * data.productIDs.length)];

  // Add to cart
  const addRes = http.post(
    `${BASE}/api/v1/cart`,
    JSON.stringify({ product_id: productID, quantity: 1 }),
    { headers, tags: { name: "add_to_cart" } }
  );
  check(addRes, { "add to cart 200": (r) => r.status === 200 });

  sleep(0.2);

  // Checkout
  const orderRes = http.post(`${BASE}/api/v1/orders`, null, {
    headers,
    tags: { name: "create_order" },
  });
  check(orderRes, {
    "order created": (r) => r.status === 201,
    "order has id": (r) => r.json("data.id") !== undefined,
  });

  errorRate.add(orderRes.status !== 201);
  sleep(1);
}
