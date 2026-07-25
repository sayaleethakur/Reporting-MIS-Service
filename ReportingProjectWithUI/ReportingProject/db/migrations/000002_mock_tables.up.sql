-- 1. Seed E-commerce Mock Data

INSERT INTO report.categories (name) VALUES 
('Electronics'),
('Books'),
('Clothing'),
('Home & Kitchen');

INSERT INTO report.products (name, sku, category_id) VALUES
('Smartphone Alpha', 'ELEC-PHONE-A', 1),
('Wireless Headphones', 'ELEC-WHEAD-B', 1),
('Intro to Golang Programming', 'BOOK-GOLANG-C', 2),
('Classic Cotton T-Shirt', 'CLOT-TSHIRT-D', 3),
('Stainless Steel Kettle', 'HOME-KETTLE-E', 4);

INSERT INTO report.users (name, email) VALUES
('John Doe', 'john.doe@example.com'),
('Jane Smith', 'jane.smith@example.com'),
('Bob Johnson', 'bob.johnson@example.com');

-- Orders for John Doe (user_id = 1)
INSERT INTO report.orders (user_id, status, order_date, total_amount) VALUES
(1, 'COMPLETED', '2026-07-10 10:00:00+00', 820.00),
(1, 'PENDING', '2026-07-14 15:30:00+00', 45.00);

-- Order Items for John's Orders
-- John's Order 1 (820.00): Smartphone (1 @ 799) + Cotton T-shirt (1 @ 21)
INSERT INTO report.order_items (order_id, product_id, quantity, unit_price) VALUES
(1, 1, 1, 799.00),
(1, 4, 1, 21.00);

-- John's Order 2 (45.00): Golang book (1 @ 45)
INSERT INTO report.order_items (order_id, product_id, quantity, unit_price) VALUES
(2, 3, 1, 45.00);

-- Orders for Jane Smith (user_id = 2)
INSERT INTO report.orders (user_id, status, order_date, total_amount) VALUES
(2, 'COMPLETED', '2026-07-11 11:20:00+00', 170.00);

-- Jane's Order 3 (170.00): Wireless Headphones (1 @ 120) + Kettle (1 @ 50)
INSERT INTO report.order_items (order_id, product_id, quantity, unit_price) VALUES
(3, 2, 1, 120.00),
(3, 5, 1, 50.00);

-- Orders for Bob Johnson (user_id = 3)
INSERT INTO report.orders (user_id, status, order_date, total_amount) VALUES
(3, 'COMPLETED', '2026-07-12 09:15:00+00', 240.00);

-- Bob's Order 4 (240.00): Wireless Headphones (2 @ 120)
INSERT INTO report.order_items (order_id, product_id, quantity, unit_price) VALUES
(4, 2, 2, 120.00);


-- 2. Seed Reporting Configurations

-- Template 1: Order Details Report (Joins: orders -> users, order_items -> products -> categories)
INSERT INTO report.report_templates (id, code, name, description, base_table) VALUES
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'order_details', 'Order Details Report', 'Detailed line-item report joining orders, customers, items, products, and categories.', 'report.orders');

-- Template 1 Joins
INSERT INTO report.report_joins (template_id, join_type, table_name, alias, on_left_table, on_left_column, on_right_table, on_right_column, join_order) VALUES
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'INNER', 'report.users', 'u', 'orders', 'user_id', 'u', 'id', 1),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'INNER', 'report.order_items', 'oi', 'orders', 'id', 'oi', 'order_id', 2),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'INNER', 'report.products', 'p', 'oi', 'product_id', 'p', 'id', 3),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'LEFT', 'report.categories', 'c', 'p', 'category_id', 'c', 'id', 4);

-- Template 1 Columns
INSERT INTO report.report_columns (template_id, table_alias, column_name, alias, display_name, data_type, aggregation_func, is_selectable, is_filterable, is_sortable, is_groupable) VALUES
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'orders', 'id', 'order_id', 'Order ID', 'number', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'orders', 'order_date', 'order_date', 'Order Date', 'datetime', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'orders', 'status', 'order_status', 'Status', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'u', 'name', 'customer_name', 'Customer Name', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'u', 'email', 'customer_email', 'Customer Email', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'p', 'name', 'product_name', 'Product Name', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'p', 'sku', 'sku', 'SKU', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'c', 'name', 'category_name', 'Category', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'oi', 'quantity', 'quantity', 'Quantity', 'number', NULL, TRUE, TRUE, TRUE, TRUE),
('b1c8ef28-f682-45e0-b98a-ea34524bb561', 'oi', 'unit_price', 'unit_price', 'Unit Price', 'number', NULL, TRUE, TRUE, TRUE, TRUE);


-- Template 2: Sales Summary Report (Aggregated by Category)
INSERT INTO report.report_templates (id, code, name, description, base_table) VALUES
('a2c8ef28-f682-45e0-b98a-ea34524bb562', 'sales_summary', 'Sales Summary by Category', 'Aggregated report showing total products sold and total revenue per category.', 'report.categories');

-- Template 2 Joins
INSERT INTO report.report_joins (template_id, join_type, table_name, alias, on_left_table, on_left_column, on_right_table, on_right_column, join_order) VALUES
('a2c8ef28-f682-45e0-b98a-ea34524bb562', 'INNER', 'report.products', 'p', 'categories', 'id', 'p', 'category_id', 1),
('a2c8ef28-f682-45e0-b98a-ea34524bb562', 'INNER', 'report.order_items', 'oi', 'p', 'id', 'oi', 'product_id', 2);

-- Template 2 Columns
INSERT INTO report.report_columns (template_id, table_alias, column_name, alias, display_name, data_type, aggregation_func, is_selectable, is_filterable, is_sortable, is_groupable) VALUES
('a2c8ef28-f682-45e0-b98a-ea34524bb562', 'categories', 'name', 'category_name', 'Category Name', 'string', NULL, TRUE, TRUE, TRUE, TRUE),
('a2c8ef28-f682-45e0-b98a-ea34524bb562', 'oi', 'quantity', 'quantity_sold', 'Total Quantity Sold', 'number', 'SUM', TRUE, FALSE, TRUE, FALSE),
('a2c8ef28-f682-45e0-b98a-ea34524bb562', 'oi', 'unit_price', 'total_revenue', 'Total Revenue', 'number', 'SUM', TRUE, FALSE, TRUE, FALSE);
