**Reporting/MIS Service**
Design and develop a generic, configuration-driven Reporting/MIS Service using
Golang, PostgreSQL, and the Chi framework.
Objective
The goal is to build a reusable reporting engine that can generate reports based on
configurable report templates rather than hardcoded SQL queries or business logic.

Functional Requirements
• The reporting service should support report generation from one or more
database’s schema tables.
• It should be capable of joining data across multiple tables (typically 4–5 tables,
but the design should remain scalable for future expansion).
• Report structure (columns, aliases, joins, sorting, grouping, etc.) should be
driven through report template configuration stored in the database.
• Users should be able to apply dynamic filters at runtime without requiring any
code changes.
• The service should support configurable filtering operators (equals, contains,
between, greater than, less than, in, etc.).
• Reports should support sorting, pagination, and exporting to formats such as
Excel and CSV.
• The design should be generic enough that new reports can be introduced simply
by adding or updating configuration, without requiring application code changes.

Technical Expectations
• Technology Stack:
o Golang
o PostgreSQL
o Chi Framework
• Follow Clean Architecture principles and folder structure.
• Ensure the solution is modular, extensible, and easy to maintain.
• The reporting engine should be optimized for performance and capable of
handling large datasets efficiently.
• SQL injection vulnerabilities should be prevented through proper query
generation and parameterized queries.
Deliverables

Please prepare the following:
1. High-Level Design (HLD)
2. Database schema for report template configuration
3. API design
4. Runtime execution flow
5. Dynamic query builder approach
6. Export mechanism (Excel/CSV)
7. Error handling and logging strategy
8. Complete implementation with unit tests
The expectation is to build a generic reporting framework that can serve as a common
reporting engine for multiple modules across the platform, rather than a solution
tailored to a specific report.
