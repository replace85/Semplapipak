import { api } from './client';
import type { Client, Dashboard, Inventory, Order, Page, Product, SyncJob, User, Warehouse } from '../types/api';

export const endpoints = {
  register: (body: { email: string; name: string; password: string }) =>
    api<User>('/auth/register', { method: 'POST', body: JSON.stringify(body) }),
  login: (body: { email: string; password: string }) =>
    api<User>('/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  logout: () => api<Record<string, never>>('/auth/logout', { method: 'POST' }),
  me: () => api<User>('/auth/me'),
  dashboard: () => api<Dashboard>('/dashboard'),
  clients: () => api<Page<Client>>('/clients?page=1&limit=50&sort=name&order=asc'),
  createClient: (body: { name: string; shopCode: string; status: string }) =>
    api<Client>('/clients', { method: 'POST', body: JSON.stringify(body) }),
  products: () => api<Page<Product>>('/products?page=1&limit=50&sort=sku&order=asc'),
  createProduct: (body: { clientId: string; sku: string; name: string; status: string; priceCents: number }) =>
    api<Product>('/products', { method: 'POST', body: JSON.stringify(body) }),
  warehouses: () => api<Warehouse[]>('/warehouses'),
  createWarehouse: (body: { clientId: string; name: string; code: string }) =>
    api<Warehouse>('/warehouses', { method: 'POST', body: JSON.stringify(body) }),
  inventory: () => api<Inventory[]>('/inventory'),
  upsertInventory: (body: { clientId: string; productId: string; warehouseId: string; onHand: number; reserved: number }) =>
    api<Inventory>('/inventory', { method: 'POST', body: JSON.stringify(body) }),
  orders: () => api<Page<Order>>('/orders?page=1&limit=50&sort=ordered_at&order=desc'),
  syncOrder: (body: unknown) => api<Order>('/orders/sync', { method: 'POST', body: JSON.stringify(body) }),
  syncJobs: () => api<SyncJob[]>('/sync-jobs'),
  createSyncJob: (body: { clientId: string; type: string }) =>
    api<SyncJob>('/sync-jobs', { method: 'POST', body: JSON.stringify(body) }),
};
