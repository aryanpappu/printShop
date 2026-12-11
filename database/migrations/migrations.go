package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_000001_create_shops_table", Run: createShopsTable},
	{Name: "2026_12_11_000002_add_shop_to_users_table", Run: addShopToUsersTable},
	{Name: "2026_12_11_000003_create_price_rules_table", Run: createPriceRulesTable},
	{Name: "2026_12_11_000004_create_binding_prices_table", Run: createBindingPricesTable},
	{Name: "2026_12_11_000005_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_11_000006_create_uploads_table", Run: createUploadsTable},
	{Name: "2026_12_11_000007_create_order_items_table", Run: createOrderItemsTable},
	{Name: "2026_12_11_100001_add_super_admin_to_users_table", Run: addSuperAdminToUsersTable},
	{Name: "2026_12_11_300001_add_purged_at_to_uploads_table", Run: addPurgedAtToUploadsTable},
	{Name: "2026_12_12_100001_add_ready_notified_at_to_orders_table", Run: addReadyNotifiedAtToOrdersTable},
	{Name: "2026_12_12_100002_add_price_checks", Run: addPriceChecks},
	{Name: "2026_12_12_300001_create_services_table", Run: createServicesTable},
	{Name: "2026_12_12_300002_add_source_to_orders_table", Run: addSourceToOrdersTable},
	{Name: "2026_12_12_300003_create_order_service_lines_table", Run: createOrderServiceLinesTable},
	{Name: "2026_12_12_300004_add_default_services_to_shops", Run: addDefaultServicesToShops},
}
