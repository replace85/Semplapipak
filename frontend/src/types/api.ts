export type ApiResponse<T> = {
  data: T;
  message: string;
  error: null | { code: string; details?: unknown };
};

export type Page<T> = {
  items: T[];
  total: number;
  page: number;
  limit: number;
};

export type User = { id: string; email: string; name: string; role: 'admin' | 'manager' };
export type Dashboard = { clients: number; products: number; orders: number; warehouses: number };
export type Client = { id: string; name: string; shopCode: string; status: string; createdAt: string };
export type Product = { id: string; clientId: string; sku: string; name: string; status: string; priceCents: number };
export type Warehouse = { id: string; clientId: string; name: string; code: string };
export type Inventory = { id: string; product: Product; warehouse: Warehouse; onHand: number; reserved: number };
export type Order = { id: string; externalId: string; status: string; totalCents: number; orderedAt: string; items: unknown[] };
export type SyncJob = { id: string; clientId: string; type: string; status: string; message: string; createdAt: string };
