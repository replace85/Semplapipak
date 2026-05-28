import { createRootRoute, createRoute, createRouter, Link, Outlet, redirect } from '@tanstack/react-router';
import { Package, RefreshCcw, Settings, ShoppingCart } from 'lucide-react';

import { queryClient } from '../query/client';
import { keys } from '../query/keys';
import { endpoints } from '../api/endpoints';
import { LoginPage } from '../pages/LoginPage';
import { DashboardPage } from '../pages/DashboardPage';
import { ProductsPage } from '../pages/ProductsPage';
import { InventoryPage } from '../pages/InventoryPage';
import { OrdersPage } from '../pages/OrdersPage';

const rootRoute = createRootRoute({
  component: () => (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">Semplapipak</div>
        <nav>
          <Link to="/" activeProps={{ className: 'active' }}>Overview</Link>
          <Link to="/products" activeProps={{ className: 'active' }}><Package size={18} /> Products</Link>
          <Link to="/inventory" activeProps={{ className: 'active' }}><Settings size={18} /> Inventory</Link>
          <Link to="/orders" activeProps={{ className: 'active' }}><ShoppingCart size={18} /> Orders</Link>
          <Link to="/sync" activeProps={{ className: 'active' }}><RefreshCcw size={18} /> Sync</Link>
        </nav>
      </aside>
      <main className="content">
        <Outlet />
      </main>
    </div>
  ),
});

const protectedBeforeLoad = async () => {
  try {
    await queryClient.fetchQuery({ queryKey: keys.me, queryFn: endpoints.me, retry: false });
  } catch {
    throw redirect({ to: '/login' });
  }
};

const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  beforeLoad: protectedBeforeLoad,
  component: DashboardPage,
});

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/login',
  component: LoginPage,
});

const productsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/products',
  beforeLoad: protectedBeforeLoad,
  component: ProductsPage,
});

const inventoryRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/inventory',
  beforeLoad: protectedBeforeLoad,
  component: InventoryPage,
});

const ordersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/orders',
  beforeLoad: protectedBeforeLoad,
  component: OrdersPage,
});

const syncRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/sync',
  beforeLoad: protectedBeforeLoad,
  component: OrdersPage,
});

export const router = createRouter({
  routeTree: rootRoute.addChildren([indexRoute, loginRoute, productsRoute, inventoryRoute, ordersRoute, syncRoute]),
});

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}
