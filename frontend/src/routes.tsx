/* eslint-disable react-refresh/only-export-components -- file ini tabel route: komponen lazy dan konfigurasi router memang satu tempat. */
import { lazy } from 'react'
import { Navigate, createBrowserRouter } from 'react-router-dom'
import { AppLayout } from './components/shared/AppLayout'
import { KDSLayout, POSLayout } from './components/shared/Layouts'
import { PermissionGate } from './components/shared/PermissionGate'
import { RequireAuth } from './components/shared/RequireAuth'
import { LoginPage } from './features/auth/LoginPage'

// Halaman di-lazy per route supaya bundel awal tidak memuat seluruh aplikasi.
// Login sengaja eager: itu layar pertama dan tidak boleh menunggu chunk kedua.
const ChangePasswordPage = lazy(() =>
  import('./features/auth/ChangePasswordPage').then((m) => ({ default: m.ChangePasswordPage })),
)
const DashboardPage = lazy(() =>
  import('./features/dashboard/DashboardPage').then((m) => ({ default: m.DashboardPage })),
)
const ForbiddenPage = lazy(() =>
  import('./features/errors/ErrorPages').then((m) => ({ default: m.ForbiddenPage })),
)
const NotFoundPage = lazy(() =>
  import('./features/errors/ErrorPages').then((m) => ({ default: m.NotFoundPage })),
)
const ExpensesPage = lazy(() =>
  import('./features/expenses/ExpensesPage').then((m) => ({ default: m.ExpensesPage })),
)
const IngredientDetailPage = lazy(() =>
  import('./features/inventory/IngredientDetailPage').then((m) => ({
    default: m.IngredientDetailPage,
  })),
)
const IngredientsPage = lazy(() =>
  import('./features/inventory/IngredientsPage').then((m) => ({ default: m.IngredientsPage })),
)
const InventoryPage = lazy(() =>
  import('./features/inventory/InventoryPage').then((m) => ({ default: m.InventoryPage })),
)
const OpnameDetailPage = lazy(() =>
  import('./features/inventory/OpnameDetailPage').then((m) => ({ default: m.OpnameDetailPage })),
)
const OpnamePage = lazy(() =>
  import('./features/inventory/OpnamePage').then((m) => ({ default: m.OpnamePage })),
)
const KitchenPage = lazy(() =>
  import('./features/kitchen/KitchenPage').then((m) => ({ default: m.KitchenPage })),
)
const CategoriesPage = lazy(() =>
  import('./features/menu/CategoriesPage').then((m) => ({ default: m.CategoriesPage })),
)
const MenuListPage = lazy(() =>
  import('./features/menu/MenuListPage').then((m) => ({ default: m.MenuListPage })),
)
const ProductDetailPage = lazy(() =>
  import('./features/menu/ProductDetailPage').then((m) => ({ default: m.ProductDetailPage })),
)
const RecipePage = lazy(() =>
  import('./features/menu/RecipePage').then((m) => ({ default: m.RecipePage })),
)
const OrderDetailPage = lazy(() =>
  import('./features/orders/OrderDetailPage').then((m) => ({ default: m.OrderDetailPage })),
)
const OrdersPage = lazy(() =>
  import('./features/orders/OrdersPage').then((m) => ({ default: m.OrdersPage })),
)
const PosPage = lazy(() =>
  import('./features/pos/PosPage').then((m) => ({ default: m.PosPage })),
)
const PurchaseDetailPage = lazy(() =>
  import('./features/purchases/PurchaseDetailPage').then((m) => ({ default: m.PurchaseDetailPage })),
)
const PurchasePage = lazy(() =>
  import('./features/purchases/PurchasePage').then((m) => ({ default: m.PurchasePage })),
)
const FinancialReportPage = lazy(() =>
  import('./features/reports/FinancialReportPage').then((m) => ({ default: m.FinancialReportPage })),
)
const InventoryReportPage = lazy(() =>
  import('./features/reports/InventoryReportPage').then((m) => ({ default: m.InventoryReportPage })),
)
const MenuPerformanceReportPage = lazy(() =>
  import('./features/reports/MenuPerformanceReportPage').then((m) => ({
    default: m.MenuPerformanceReportPage,
  })),
)
const SalesReportPage = lazy(() =>
  import('./features/reports/SalesReportPage').then((m) => ({ default: m.SalesReportPage })),
)
const ShiftReportPage = lazy(() =>
  import('./features/reports/ShiftReportPage').then((m) => ({ default: m.ShiftReportPage })),
)
const TaxSettingsPage = lazy(() =>
  import('./features/settings/TaxSettingsPage').then((m) => ({ default: m.TaxSettingsPage })),
)
const SettingsPage = lazy(() =>
  import('./features/settings/SettingsPage').then((m) => ({ default: m.SettingsPage })),
)
const UsersPage = lazy(() =>
  import('./features/settings/UsersPage').then((m) => ({ default: m.UsersPage })),
)
const RolesPage = lazy(() =>
  import('./features/settings/RolesPage').then((m) => ({ default: m.RolesPage })),
)
const PaymentMethodsPage = lazy(() =>
  import('./features/settings/PaymentMethodsPage').then((m) => ({ default: m.PaymentMethodsPage })),
)
const AuditLogPage = lazy(() =>
  import('./features/audit/AuditLogPage').then((m) => ({ default: m.AuditLogPage })),
)
const ShiftDetailPage = lazy(() =>
  import('./features/shifts/ShiftDetailPage').then((m) => ({ default: m.ShiftDetailPage })),
)
const ShiftsPage = lazy(() =>
  import('./features/shifts/ShiftsPage').then((m) => ({ default: m.ShiftsPage })),
)
const SuppliersPage = lazy(() =>
  import('./features/suppliers/SuppliersPage').then((m) => ({ default: m.SuppliersPage })),
)
const TablesPage = lazy(() =>
  import('./features/tables/TablesPage').then((m) => ({ default: m.TablesPage })),
)
const WastePage = lazy(() =>
  import('./features/waste/WastePage').then((m) => ({ default: m.WastePage })),
)

export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  {
    element: <RequireAuth />,
    children: [
      { path: '/change-password', element: <ChangePasswordPage /> },
      { path: '/', element: <Navigate to="/dashboard" replace /> },
      {
        path: '/pos',
        element: <POSLayout />,
        children: [
          {
            index: true,
            element: (
              <PermissionGate perm="orders.create" redirect="/403">
                <PosPage />
              </PermissionGate>
            ),
          },
          { path: '*', element: <NotFoundPage /> },
        ],
      },
      {
        path: '/kitchen',
        element: <KDSLayout />,
        children: [
          {
            index: true,
            element: (
              <PermissionGate perm="kitchen.orders.view" redirect="/403">
                <KitchenPage />
              </PermissionGate>
            ),
          },
          { path: '*', element: <NotFoundPage /> },
        ],
      },
      {
        element: <AppLayout />,
        children: [
          { path: '/dashboard', element: <DashboardPage /> },
          {
            path: '/orders',
            element: (
              <PermissionGate perm="orders.view" redirect="/403">
                <OrdersPage />
              </PermissionGate>
            ),
          },
          {
            path: '/orders/:id',
            element: (
              <PermissionGate perm="orders.view" redirect="/403">
                <OrderDetailPage />
              </PermissionGate>
            ),
          },
          { path: '/tables', element: <TablesPage /> },
          { path: '/menu', element: <MenuListPage /> },
          { path: '/menu/categories', element: <CategoriesPage /> },
          { path: '/menu/:id', element: <ProductDetailPage /> },
          { path: '/ingredients', element: <IngredientsPage /> },
          { path: '/ingredients/:id', element: <IngredientDetailPage /> },
          {
            path: '/recipes/:variantId',
            element: (
              <PermissionGate perm="recipes.view" redirect="/403">
                <RecipePage />
              </PermissionGate>
            ),
          },
          {
            path: '/inventory',
            element: (
              <PermissionGate perm="inventory.view" redirect="/403">
                <InventoryPage />
              </PermissionGate>
            ),
          },
          {
            path: '/inventory/opname',
            element: (
              <PermissionGate perm="stock_opname.view" redirect="/403">
                <OpnamePage />
              </PermissionGate>
            ),
          },
          {
            path: '/inventory/opname/:id',
            element: (
              <PermissionGate perm="stock_opname.view" redirect="/403">
                <OpnameDetailPage />
              </PermissionGate>
            ),
          },
          {
            path: '/purchase',
            element: (
              <PermissionGate perm="purchases.view" redirect="/403">
                <PurchasePage />
              </PermissionGate>
            ),
          },
          {
            path: '/purchase/:id',
            element: (
              <PermissionGate perm="purchases.view" redirect="/403">
                <PurchaseDetailPage />
              </PermissionGate>
            ),
          },
          { path: '/suppliers', element: <SuppliersPage /> },
          {
            path: '/waste',
            element: (
              <PermissionGate perm="waste.view" redirect="/403">
                <WastePage />
              </PermissionGate>
            ),
          },
          {
            path: '/shifts',
            element: (
              <PermissionGate perm="shifts.view_all" redirect="/403">
                <ShiftsPage />
              </PermissionGate>
            ),
          },
          {
            path: '/shifts/:id',
            element: (
              <PermissionGate perm="shifts.view" redirect="/403">
                <ShiftDetailPage />
              </PermissionGate>
            ),
          },
          {
            path: '/expenses',
            element: (
              <PermissionGate perm="expenses.view" redirect="/403">
                <ExpensesPage />
              </PermissionGate>
            ),
          },
          { path: '/reports', element: <Navigate to="/reports/sales" replace /> },
          {
            path: '/reports/sales',
            element: (
              <PermissionGate perm="reports.sales.view" redirect="/403">
                <SalesReportPage />
              </PermissionGate>
            ),
          },
          {
            path: '/reports/financial',
            element: (
              <PermissionGate perm="reports.profit.view" redirect="/403">
                <FinancialReportPage />
              </PermissionGate>
            ),
          },
          {
            path: '/reports/inventory',
            element: (
              <PermissionGate perm="reports.inventory.view" redirect="/403">
                <InventoryReportPage />
              </PermissionGate>
            ),
          },
          {
            path: '/reports/menu-performance',
            element: (
              <PermissionGate perm="reports.menu_performance.view" redirect="/403">
                <MenuPerformanceReportPage />
              </PermissionGate>
            ),
          },
          {
            path: '/reports/shifts',
            element: (
              <PermissionGate perm="reports.shift.view" redirect="/403">
                <ShiftReportPage />
              </PermissionGate>
            ),
          },
          {
            path: '/settings',
            element: (
              <PermissionGate perm="settings.view" redirect="/403">
                <SettingsPage />
              </PermissionGate>
            ),
          },
          {
            path: '/settings/users',
            element: (
              <PermissionGate perm="users.view" redirect="/403">
                <UsersPage />
              </PermissionGate>
            ),
          },
          {
            path: '/settings/roles',
            element: (
              <PermissionGate perm="roles.view" redirect="/403">
                <RolesPage />
              </PermissionGate>
            ),
          },
          {
            path: '/settings/tax',
            element: (
              <PermissionGate perm="settings.view" redirect="/403">
                <TaxSettingsPage />
              </PermissionGate>
            ),
          },
          {
            path: '/settings/payment-methods',
            element: (
              <PermissionGate perm="settings.view" redirect="/403">
                <PaymentMethodsPage />
              </PermissionGate>
            ),
          },
          {
            path: '/audit-logs',
            element: (
              <PermissionGate perm="audit.view" redirect="/403">
                <AuditLogPage />
              </PermissionGate>
            ),
          },
          { path: '/403', element: <ForbiddenPage /> },
          { path: '*', element: <NotFoundPage /> },
        ],
      },
    ],
  },
])
