-- Create report schema
CREATE SCHEMA IF NOT EXISTS report;

-- Create report_templates table
CREATE TABLE IF NOT EXISTS report.report_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    base_table VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create report_joins table
CREATE TABLE IF NOT EXISTS report.report_joins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES report.report_templates(id) ON DELETE CASCADE,
    join_type VARCHAR(20) NOT NULL DEFAULT 'INNER', -- INNER, LEFT, RIGHT, FULL
    table_name VARCHAR(100) NOT NULL,
    alias VARCHAR(50) NOT NULL,
    on_left_table VARCHAR(100) NOT NULL,
    on_left_column VARCHAR(100) NOT NULL,
    on_right_table VARCHAR(100) NOT NULL,
    on_right_column VARCHAR(100) NOT NULL,
    join_order INT NOT NULL DEFAULT 0,
    CONSTRAINT unique_join_alias UNIQUE (template_id, alias)
);

-- Create report_columns table
CREATE TABLE IF NOT EXISTS report.report_columns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES report.report_templates(id) ON DELETE CASCADE,
    table_alias VARCHAR(50) NOT NULL, -- Matches template base_table or join alias
    column_name VARCHAR(100) NOT NULL,
    alias VARCHAR(100) NOT NULL, -- Unique runtime parameter and JSON key (e.g. "customer_email")
    display_name VARCHAR(255) NOT NULL, -- Header for Excel/CSV export
    data_type VARCHAR(50) NOT NULL, -- string, number, boolean, date, datetime
    aggregation_func VARCHAR(20), -- SUM, COUNT, AVG, MIN, MAX (nullable)
    is_selectable BOOLEAN NOT NULL DEFAULT TRUE,
    is_filterable BOOLEAN NOT NULL DEFAULT TRUE,
    is_sortable BOOLEAN NOT NULL DEFAULT TRUE,
    is_groupable BOOLEAN NOT NULL DEFAULT TRUE,
    CONSTRAINT unique_column_alias UNIQUE (template_id, alias)
);
