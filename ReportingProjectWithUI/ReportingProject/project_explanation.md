# Reporting/MIS Service - Project Explanation Guide

## 1. The Core Concept (The Elevator Pitch)

### The Problem it Solves:
In most applications, when business teams want a new report (e.g., "sales by region" or "weekly user registrations"), a developer has to:
1. Write a custom SQL query in the backend.
2. Create Go structures to hold the result.
3. Code a new API endpoint.
4. Deploy the code to production.

This takes days or weeks, and it is highly repetitive work.

### The Solution (This Service):
We built a **Generic, Configuration-Driven Reporting Engine**. 
Instead of hardcoding SQL queries in Go files, we store the report structures (which tables to query, how to join them, and which columns to select) as configurations in PostgreSQL. 

If business teams want a new report, you **don't write any Go code or redeploy the server**. You simply add a configuration row in the database, and the report goes live instantly!

---

## 2. Analogy: The Restaurant Menu
* **Traditional Approach (Hardcoded):** Every time the chef wants to add a new dish to the menu, they have to rebuild the entire restaurant menu cards physically, reprint them, and redistribute them (redeploying code).
* **Our Approach (Config-Driven):** The menu is loaded dynamically on a digital tablet from a database. To add a new dish, the chef just enters the name and price in their admin panel, and the tablet menu updates instantly (adding DB configs).

---

## 3. How the Engine Works (The 3-Step Flow)

```
[ Client Request ] ---> [ Engine Fetches DB Config ] ---> [ Compiles & Runs Safe SQL ] ---> [ Output JSON / Excel ]
```

When a user calls the report API, the service executes three steps:

### Step 1: Client Request
The client sends a `POST` request specifying what report they want (e.g., `order_details`), what columns they want to see, and how to filter/sort the data.
*Example payload:* "Show me `order_id` and `customer_name` for `Electronics` categories, sorted by price."

### Step 2: Config Loading
The engine goes to PostgreSQL and pulls the **Report Template** metadata matching `order_details`. It loads:
* The primary table (`report.orders`).
* The join tables and their relationship columns (`LEFT JOIN report.users on ...`).
* The properties of the columns (what is selectable, what is filterable).

### Step 3: SQL Generation & Execution
The engine's **Query Builder** dynamically builds the SQL text:
1. It projects the fields into the `SELECT` clause.
2. It sets up the `FROM` and `JOIN` statements.
3. It binds the filters securely as parameterized inputs (`$1`, `$2`) to prevent **SQL injection**.
4. It executes the query and parses the rows dynamically into JSON or streams them into files (CSV/Excel).

---

## 4. Key Architectural Highlights (What makes it special?)

If your colleague asks about the technical design, highlight these three points:

### 1. Clean Architecture Layering
We divided the project into four clean layers so the code is easy to maintain:
* **Domain:** Core data contracts (models, requests/responses) and repository interfaces.
* **Repository:** Pure database reads/writes using `pgxpool`.
* **Service:** Core business logic (Query Builder and Excelizer exporters).
* **Delivery:** Routing and HTTP handlers using `Chi`.

### 2. SQL Injection Prevention
Security is handled at the framework level:
* **Parameters Binding:** User inputs (like search filters) are never added as plain text strings into the query. They are bound strictly as parameters (`$1`, `$2`), which standardizes values and blocks malicious query syntax.
* **Regex Whitelisting:** Any table or column identifiers loaded from the database config are strictly checked against regex expressions (`^[a-zA-Z_][a-zA-Z0-9_]*$`). Destructive commands (like `DROP` or `DELETE`) are blocked because they require characters like spaces and semicolons, which are rejected by our validation.

### 3. OOM-Safe Batch Streaming (High Scalability)
For large reports (e.g., millions of rows), loading everything into RAM at once to write an Excel file causes the server to crash due to **OOM (Out-of-Memory)** errors.
* **Batch Fetching:** Our service queries the database in loops of **5,000 rows** at a time.
* **Stream Writing:** It writes each batch to the Excel file using Excelize's `StreamWriter` and flushes it immediately, discarding the batch from memory.
* **Sheet Splitting:** Once a worksheet hits **10,000 rows**, the writer automatically creates a new tab sheet (`Report_Page_2`), keeping the file organized and fast to load.
* *Result:* The server's RAM usage remains flat and low, whether exporting 1,000 or 10,000,000 records.

---

## 5. Database Configuration Tables (The Metadata)

To drive reports dynamically without code changes, we store metadata in three simple tables inside the `report` database schema. Here is how they work:

### 1. `report.report_templates` (The Report Header)
This table registers the report and defines where it starts querying.
* **Key Columns:**
  * `code`: The unique identifier for the API (e.g., `order_details`).
  * `name`: The user-friendly name of the report (e.g., `"Order Details Report"`).
  * `base_table`: The starting table for the query (e.g., `report.orders`).

### 2. `report.report_joins` (The Relationships)
If a report needs to fetch data from multiple tables, this table defines how those tables connect (like standard SQL joins).
* **Key Columns:**
  * `join_type`: How tables link together (`INNER`, `LEFT`, `RIGHT`).
  * `table_name`: The target table to join (e.g., `report.users`).
  * `alias`: The short nickname for that table (e.g., `u`).
  * `on_left_table` & `on_left_column`: The source matching key (e.g., join on `orders.user_id`).
  * `on_right_table` & `on_right_column`: The target matching key (e.g., matching `u.id`).
  * `join_order`: The sequential order in which to run the joins (e.g., join 1, then join 2).

### 3. `report.report_columns` (The Fields Registry)
This table registers all fields that can be projected, sorted, or filtered. Any column that the client can request must be configured here.
* **Key Columns:**
  * `table_alias`: Which table/alias this column belongs to (e.g., `u` for users).
  * `column_name`: The actual name of the column in the database (e.g., `email`).
  * `alias`: The unique name sent in requests and returned in JSON (e.g., `customer_email`).
  * `display_name`: The friendly name used for Excel/CSV headers (e.g., `"Customer Email"`).
  * `data_type`: The category of data (`string`, `number`, `datetime`).
  * `aggregation_func`: Set to `SUM`, `COUNT`, `AVG` if the field needs aggregation (e.g., total sales).
  * **Flag Columns:**
    * `is_selectable`: Can the client query this field? (`TRUE` / `FALSE`)
    * `is_filterable`: Can the client use this field to filter results? (`TRUE` / `FALSE`)
    * `is_sortable`: Can the client sort by this field? (`TRUE` / `FALSE`)
    * `is_groupable`: Should this field be grouped when aggregations are present? (`TRUE` / `FALSE`)

