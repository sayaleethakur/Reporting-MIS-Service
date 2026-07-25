# Reporting/MIS Service - Developer API Documentation

Welcome to the Reporting Engine documentation! This guide is written to help you understand how this service works, what the APIs do, how to call them, and how to define new reports without writing Go code.

---

## What is this Service?
Normally, to create a new report, you have to write a custom SQL query, write Go structs, set up a new router path, and redeploy the code. 

**This service does all of that dynamically.** 
Instead of hardcoding, we store the database details (tables, joins, and columns) in configuration tables. When you call the API, the engine fetches the config, dynamically builds a safe SQL query, runs it, and returns the data as JSON or downloads it as a CSV/Excel file.

---

## Summary of Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| **GET** | `/api/v1/reports` | Returns a list of all reports configured in the system. |
| **POST** | `/api/v1/reports/{code}/data` | Executes a report and returns paginated data in JSON format. |
| **POST** | `/api/v1/reports/{code}/export` | Downloads the report data as a styled Excel (`.xlsx`) or CSV file. |

---

## 1. List Report Templates
Use this endpoint to find out what reports are available to run and what their unique codes are.

* **HTTP Method:** `GET`
* **URL:** `http://localhost:3000/api/v1/reports`
* **Request Headers:** None
* **Request Body:** None

### Example JSON Response
```json
[
  {
    "id": "b1c8ef28-f682-45e0-b98a-ea34524bb561",
    "code": "order_details",
    "name": "Order Details Report",
    "description": "Detailed line-item report joining orders, customers, items, products, and categories.",
    "base_table": "report.orders",
    "created_at": "2026-07-15T19:00:00Z",
    "updated_at": "2026-07-15T19:00:00Z"
  }
]
```
> **What a Fresher should know:** The `code` (e.g., `"order_details"`) is the unique key you will use in the URL path of the data and export endpoints.

---

## 2. Get Report Data
This is the core endpoint. You send it the report code and specify which columns you want to view, how to filter, and how to sort/paginate.

* **HTTP Method:** `POST`
* **URL:** `http://localhost:3000/api/v1/reports/{code}/data`
* **Request Headers:** `Content-Type: application/json`

### The Request Payload Explained (Step-by-Step)
Here is a full request payload with all options configured:
```json
{
  "selected_columns": ["order_id", "customer_name", "unit_price"],
  "filters": [
    {
      "column_alias": "order_status",
      "operator": "equals",
      "values": ["COMPLETED"]
    }
  ],
  "sort": [
    {
      "column_alias": "unit_price",
      "direction": "DESC"
    }
  ],
  "pagination": {
    "limit": 10,
    "offset": 0
  }
}
```

#### Request Fields Breakdown:
* **`selected_columns`** *(Array of Strings)*:
  * **What it does:** Lists which columns you want returned.
  * **Fresher tip:** If you leave it empty (`[]`), the engine automatically returns **all** columns that are configured for this report.
* **`filters`** *(Array of Objects)*:
  * **What it does:** Narrows down the results (like a `WHERE` clause in SQL).
  * **Fields inside a filter:**
    * `column_alias`: The alias name of the column you are filtering on.
    * `operator`: How to compare. (See the **Operators Guide** below).
    * `values`: An array of values to compare against. Always send values as strings; the engine automatically handles type conversions.
* **`sort`** *(Array of Objects)*:
  * **What it does:** Orders your data.
  * **Fields inside sort:**
    * `column_alias`: The column you want to sort by.
    * `direction`: Must be either `"ASC"` (ascending, A-Z/low-to-high) or `"DESC"` (descending, Z-A/high-to-low).
* **`pagination`** *(Object)*:
  * **What it does:** Splits large volumes of data into smaller pages.
  * **Fields inside pagination:**
    * `limit`: How many records to return per request (e.g. `10`).
    * `offset`: How many records to skip (e.g. `0` for page 1, `10` for page 2).

---

### Understanding the JSON Response
The response is structured into two main parts: `metadata` and `data`.

```json
{
  "metadata": {
    "total_records": 150,
    "limit": 10,
    "offset": 0,
    "columns": [
      {"alias": "order_id", "display_name": "Order ID", "data_type": "number"},
      {"alias": "customer_name", "display_name": "Customer Name", "data_type": "string"},
      {"alias": "unit_price", "display_name": "Unit Price", "data_type": "number"}
    ]
  },
  "data": [
    {
      "order_id": 1,
      "customer_name": "John Doe",
      "unit_price": 799.00
    }
  ]
}
```
#### Response Fields Breakdown:
* **`metadata`**: Contains pagination helper values. 
  * `total_records`: The total count of matching rows in the database (useful for rendering pagination buttons in the UI).
  * `columns`: Tells your frontend what the column headers are, how to display them (`display_name`), and what type of data they hold (`data_type`).
* **`data`**: An array of objects. Each object represents one row of data. The keys in the object match the aliases you chose.

---

## 3. Export Report (File Download)
This endpoint runs the report and directly returns a file stream you can save.

* **HTTP Method:** `POST`
* **URL:** `http://localhost:3000/api/v1/reports/{code}/export?format={csv|xlsx}`
* **Query Parameter:** `format` can be either `csv` or `xlsx` (Excel). If omitted, it defaults to `csv`.
* **Request Body:** Same request payload structure as `Get Report Data` (Optional). You can pass filters in the body to export a filtered subset.
* **Response Content-Types:**
  * For CSV: `text/csv`
  * For Excel: `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

---

## Dynamic Filtering: Operators Guide
Here is the cheat sheet for using operators in the `filters` block:

| Operator | Explanation | Values Count | Values Example | SQL Equivalent |
| :--- | :--- | :--- | :--- | :--- |
| **`equals`** | Exact match | Exactly 1 | `["COMPLETED"]` | `col = 'COMPLETED'` |
| **`not_equals`** | Exclude value | Exactly 1 | `["PENDING"]` | `col != 'PENDING'` |
| **`contains`** | Text search (case-insensitive) | Exactly 1 | `["john"]` | `col ILIKE '%john%'` |
| **`gt`** | Greater than | Exactly 1 | `["100"]` | `col > 100` |
| **`lt`** | Less than | Exactly 1 | `["50.50"]` | `col < 50.50` |
| **`gte`** | Greater than or equal to | Exactly 1 | `["5"]` | `col >= 5` |
| **`lte`** | Less than or equal to | Exactly 1 | `["10"]` | `col <= 10` |
| **`between`** | Between a range (inclusive) | Exactly 2 | `["2026-07-01", "2026-07-31"]` | `col BETWEEN '2026-07-01' AND '2026-07-31'` |
| **`in`** | Matches any item in list | 1 or more | `["COMPLETED", "SHIPPED"]` | `col IN ('COMPLETED', 'SHIPPED')` |

---

## Troubleshooting FAQ for Freshers

### 1. Why did I get a `400 Bad Request` saying `"column ... is not filterable"`?
* **Answer:** For security and performance, only columns marked `is_filterable = TRUE` in the database configuration tables can be used in the `filters` block. Check the report configuration.

### 2. Why did I get an error saying `"column ... must appear in the GROUP BY clause"`?
* **Answer:** If a report contains columns with aggregate functions (like `SUM(quantity_sold)`), all columns that are **not** aggregated must be marked `is_groupable = TRUE` so the database can group results properly.

### 3. How do I test the file export in Postman?
* **Answer:** Instead of clicking the big blue **Send** button, click the small down arrow right next to it and select **Send and Download**. Postman will run the request and prompt you to save the resulting Excel/CSV file to your desktop.


<!-- neosoft@tranpllap004131:~/Downloads$ sudo docker run -d --name postgres-db -e POSTGRES_USER=myuser -e POSTGRES_PASSWORD=mypassword -e POSTGRES_DB=mydatabase -p 5432:5432 -v postgres_data:/var/lib/postgresql/data postgres:17 -->
