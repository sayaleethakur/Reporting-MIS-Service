# High-Level Design (HLD) - Reporting/MIS Service

This document defines the High-Level Design (HLD) for the generic, configuration-driven **Reporting/MIS Service**. 

---

## 1. System Overview & Objectives
The goal of this service is to replace static, hardcoded reporting endpoints with a **reusable reporting engine**. Instead of writing SQL queries, database models, and routes for every new business request, the service generates reports dynamically based on templates stored in the database.

### Core Architecture Goals:
1. **Zero Redeployment:** Introduce new reports simply by adding rows in PostgreSQL tables.
2. **Clean Architecture:** Standardize presentation, business logic, data access, and models.
3. **Prevention of SQL Injection:** Ensure every client request goes through whitelisting and parameterized value binding.
4. **Out-of-Memory (OOM) Protection:** Stream large datasets in batches to avoid server crashes.

---

## 2. System Architecture Layout

The application is structured into four modular layers based on Clean Architecture:

```text
       ┌────────────────────────┐
       │   Client Browser/UI    │
       └───────────┬────────────┘
                   │ HTTP JSON / File Stream
                   ▼
       ┌────────────────────────┐
       │    Delivery Layer      │ <--- Chi HTTP Handlers
       └───────────┬────────────┘
                   │ Decode Requests
                   ▼
       ┌────────────────────────┐
       │     Service Layer      │ <--- Query Builder & Stream Exporters
       └───────────┬────────────┘
                   │ Fetch Config / Map Results
                   ▼
       ┌────────────────────────┐
       │    Repository Layer    │ <--- pgxpool Database Connection
       └───────────┬────────────┘
                   │ Parameterized SQL Execution
                   ▼
       ┌────────────────────────┐
       │  PostgreSQL Database   │ <--- Seeding & Reporting Tables
       └────────────────────────┘
```

* **Presentation (Delivery) Layer:** Maps endpoints, parses inputs, and handles error propagation to HTTP status codes.
* **Business Logic (Service) Layer:** Orchestrates loading template rules, invoking the SQL Query Builder, and routing results to file stream writers (Excel/CSV).
* **Data Access (Repository) Layer:** Queries configuration tables and executes compiled parameterized queries.

---

## 3. Database Schema Design (Configurations)

Three metadata tables drive report generation. They reside in the `report` schema:

```mermaid
erDiagram
    REPORT_TEMPLATES ||--o{ REPORT_JOINS : "contains joins"
    REPORT_TEMPLATES ||--o{ REPORT_COLUMNS : "maps columns"

    REPORT_TEMPLATES {
        uuid id PK
        varchar code UNIQUE "report identifier"
        varchar name "display title"
        text description
        varchar base_table "e.g. report.orders"
        timestamp created_at
    }

    REPORT_JOINS {
        uuid id PK
        uuid template_id FK "references report_templates"
        varchar join_type "INNER, LEFT, RIGHT, FULL"
        varchar table_name "joined table name"
        varchar alias "unique join nickname"
        varchar on_left_table "left side matching table alias"
        varchar on_left_column "left side primary/foreign key"
        varchar on_right_table "right side matching table alias"
        varchar on_right_column "right side matching key"
        int join_order "evaluation sequence"
    }

    REPORT_COLUMNS {
        uuid id PK
        uuid template_id FK "references report_templates"
        varchar table_alias "matching table/join alias"
        varchar column_name "raw db field name"
        varchar alias UNIQUE "JSON output key"
        varchar display_name "Excel/CSV header text"
        varchar data_type "string, number, datetime, boolean"
        varchar aggregation_func "SUM, COUNT, AVG, MIN, MAX"
        boolean is_selectable
        boolean is_filterable
        boolean is_sortable
        boolean is_groupable
    }
```

---

## 4. API Interface Specifications

### 1. List Report Templates
* **Method:** `GET`
* **Path:** `/api/v1/reports`
* **Response Body:** Array of registered templates (ID, code, name, description, base_table).

### 2. Fetch Report Data
* **Method:** `POST`
* **Path:** `/api/v1/reports/{code}/data`
* **Request Payload:**
```json
{
  "selected_columns": ["alias_1", "alias_2"],
  "filters": [
    { "column_alias": "alias_1", "operator": "equals", "values": ["COMPLETED"] }
  ],
  "sort": [
    { "column_alias": "alias_2", "direction": "DESC" }
  ],
  "pagination": { "limit": 10, "offset": 0 }
}
```
* **Response Payload:** Contains a `metadata` header with page stats and column details, and `data` containing JSON record objects.

### 3. File Stream Export
* **Method:** `POST`
* **Path:** `/api/v1/reports/{code}/export?format={csv|xlsx}`
* **Response:** File attachment stream (`text/csv` or `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`).

---

## 5. Core Engine Features

### A. SQL Injection Mitigation & Identifier Whitelisting
To prevent database compromise:
* **System Identifiers (Tables, Columns, Aliases):** Strictly validated against regex whitelists:
  * Table names: `^[a-zA-Z_][a-zA-Z0-9_]*(?:\.[a-zA-Z_][a-zA-Z0-9_]*)?$`
  * Column/Alias names: `^[a-zA-Z_][a-zA-Z0-9_]*$`
  * Any identifier containing invalid characters (spaces, semicolons, dashes, quotes) is immediately rejected.
* **Input Values (Search Values):** Never concatenated directly into SQL text. Every filter condition utilizes database parameter placeholders (`$1`, `$2`, etc.), enforcing proper driver-level escaping.

### B. Dynamic Aggregations & Grouping
* If the user selects a field with an aggregation function (e.g. `SUM`, `COUNT`), the query builder automatically identifies this and appends a `GROUP BY` clause containing all non-aggregated select columns.

### C. OOM-Safe Batch Streaming
For large datasets (millions of lines):
1. **Loop-based Pagination:** The exporter queries the database in loops of **5,000 rows** using database cursor offsets.
2. **Chunked Flushing:** Rows are formatted and written dynamically to the output writer. 
3. **Tab Splitting:** For Excel files, the stream writer automatically splits records into separate tabs (`Report_Page_1`, `Report_Page_2`) after **10,000 rows** to manage Excel parsing memory.

---

## 6. Verification & Logs Strategy
* All server logs are written in structured JSON to stdout using the standard library `slog`.
* A request logging middleware traces: `duration`, `method`, `status code`, `path`, and caller `IP`.
* Comprehensive testing verifies basic selections, multiple join structures, operators validation, aggregations logic, and injection checks.
