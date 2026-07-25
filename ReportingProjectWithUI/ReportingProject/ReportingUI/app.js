const API_BASE_URL = 'http://localhost:3000/api/v1';

// DOM elements mapping
const reportSelect = document.getElementById('reportSelect');
const reportDesc = document.getElementById('reportDesc');
const columnsSection = document.getElementById('columnsSection');
const columnsContainer = document.getElementById('columnsContainer');
const sortSection = document.getElementById('sortSection');
const sortColumnSelect = document.getElementById('sortColumnSelect');
const sortDirSelect = document.getElementById('sortDirSelect');
const limitSelect = document.getElementById('limitSelect');
const filtersSection = document.getElementById('filtersSection');
const filtersList = document.getElementById('filtersList');
const addFilterBtn = document.getElementById('addFilterBtn');
const runQueryBtn = document.getElementById('runQueryBtn');
const exportExcelBtn = document.getElementById('exportExcelBtn');
const exportCSVBtn = document.getElementById('exportCSVBtn');
const resultsTable = document.getElementById('resultsTable');
const recordCount = document.getElementById('recordCount');
const paginationFooter = document.getElementById('paginationFooter');
const pageInfo = document.getElementById('pageInfo');
const prevPageBtn = document.getElementById('prevPageBtn');
const nextPageBtn = document.getElementById('nextPageBtn');
const selectAllColsBtn = document.getElementById('selectAllCols');
const deselectAllColsBtn = document.getElementById('deselectAllCols');

// Local State
let currentReportCode = '';
let reportColumnsList = []; // Holds list of {alias, display_name, data_type}
let activeFilters = [];
let currentPageOffset = 0;
let totalRecordsFound = 0;

// Initialize on DOM load
document.addEventListener('DOMContentLoaded', () => {
    fetchTemplatesList();
    registerEventListeners();
});

function registerEventListeners() {
    reportSelect.addEventListener('change', handleReportSelectionChange);
    addFilterBtn.addEventListener('click', addFilterRow);
    runQueryBtn.addEventListener('click', () => {
        currentPageOffset = 0;
        executeReportDataQuery();
    });
    exportExcelBtn.addEventListener('click', () => downloadReportFile('xlsx'));
    exportCSVBtn.addEventListener('click', () => downloadReportFile('csv'));
    prevPageBtn.addEventListener('click', handlePrevPage);
    nextPageBtn.addEventListener('click', handleNextPage);
    limitSelect.addEventListener('change', () => {
        currentPageOffset = 0;
        if (currentReportCode) executeReportDataQuery();
    });
    selectAllColsBtn.addEventListener('click', () => toggleAllCheckboxes(true));
    deselectAllColsBtn.addEventListener('click', () => toggleAllCheckboxes(false));
}

// Fetch configured reports list
async function fetchTemplatesList() {
    try {
        const response = await fetch(`${API_BASE_URL}/reports`);
        if (!response.ok) throw new Error('Failed to load templates list');
        const templates = await response.json();
        
        templates.forEach(tpl => {
            const opt = document.createElement('option');
            opt.value = tpl.code;
            opt.textContent = tpl.name;
            opt.dataset.description = tpl.description || '';
            reportSelect.appendChild(opt);
        });
    } catch (err) {
        showErrorInTable(`Failed to connect to the backend server: ${err.message}. Make sure the Go backend is running on port 3000.`);
    }
}

// Handlers for report select change
async function handleReportSelectionChange(e) {
    const selectedCode = e.target.value;
    currentReportCode = selectedCode;
    
    // Reset filters list and state
    filtersList.innerHTML = '';
    currentPageOffset = 0;
    
    if (!selectedCode) {
        // Disable interactive elements
        reportDesc.textContent = '';
        columnsSection.classList.add('disabled');
        sortSection.classList.add('disabled');
        filtersSection.classList.add('disabled');
        paginationFooter.classList.add('disabled');
        runQueryBtn.disabled = true;
        exportExcelBtn.disabled = true;
        exportCSVBtn.disabled = true;
        
        columnsContainer.innerHTML = '<span class="placeholder-text">Please choose a report first.</span>';
        resetTablePlaceholder();
        return;
    }
    
    const selectedOpt = e.target.options[e.target.selectedIndex];
    reportDesc.textContent = selectedOpt.dataset.description || '';

    // Fetch report schema (columns) dynamically by executing a 0-limit query
    try {
        const schemaRes = await fetch(`${API_BASE_URL}/reports/${selectedCode}/data`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                selected_columns: [],
                filters: [],
                sort: [],
                pagination: { limit: 0, offset: 0 }
            })
        });
        
        if (!schemaRes.ok) {
            const errBody = await schemaRes.json();
            throw new Error(errBody.message || 'Failed to fetch columns schema');
        }
        
        const schema = await schemaRes.json();
        reportColumnsList = schema.metadata.columns || [];
        
        renderColumnCheckboxes();
        populateSortSelector();
        
        // Enable workspace modules
        columnsSection.classList.remove('disabled');
        sortSection.classList.remove('disabled');
        filtersSection.classList.remove('disabled');
        runQueryBtn.disabled = false;
        exportExcelBtn.disabled = false;
        exportCSVBtn.disabled = false;
        
        executeReportDataQuery();
    } catch (err) {
        showErrorInTable(`Failed to fetch report configurations: ${err.message}`);
    }
}

// Render dynamic column selection checkboxes
function renderColumnCheckboxes() {
    columnsContainer.innerHTML = '';
    reportColumnsList.forEach(col => {
        const item = document.createElement('label');
        item.className = 'checkbox-item';
        
        const chk = document.createElement('input');
        chk.type = 'checkbox';
        chk.value = col.alias;
        chk.checked = true; // Select by default
        
        item.appendChild(chk);
        item.appendChild(document.createTextNode(col.display_name));
        columnsContainer.appendChild(item);
    });
}

function toggleAllCheckboxes(checked) {
    const chks = columnsContainer.querySelectorAll('input[type="checkbox"]');
    chks.forEach(c => c.checked = checked);
}

// Populate sort column dropdown
function populateSortSelector() {
    sortColumnSelect.innerHTML = '<option value="">-- Do Not Sort --</option>';
    reportColumnsList.forEach(col => {
        const opt = document.createElement('option');
        opt.value = col.alias;
        opt.textContent = col.display_name;
        sortColumnSelect.appendChild(opt);
    });
}

// Filter Builder: Add Filter row
function addFilterRow() {
    // Clear placeholder text if it's the first filter
    if (filtersList.querySelector('.placeholder-text')) {
        filtersList.innerHTML = '';
    }

    const row = document.createElement('div');
    row.className = 'filter-row';

    // 1. Column select
    const colSel = document.createElement('select');
    colSel.className = 'form-control';
    reportColumnsList.forEach(col => {
        if (col.is_filterable) {
            const opt = document.createElement('option');
            opt.value = col.alias;
            opt.textContent = col.display_name;
            colSel.appendChild(opt);
        }
    });

    if (colSel.children.length === 0) {
        const opt = document.createElement('option');
        opt.value = "";
        opt.textContent = "-- No filterable fields --";
        colSel.appendChild(opt);
        colSel.disabled = true;
    }

    // 2. Operator select
    const opSel = document.createElement('select');
    opSel.className = 'form-control';
    const operators = [
        { value: 'equals', text: 'equals' },
        { value: 'not_equals', text: 'not equals' },
        { value: 'contains', text: 'contains' },
        { value: 'gt', text: 'greater than' },
        { value: 'lt', text: 'less than' },
        { value: 'gte', text: 'greater than or equal' },
        { value: 'lte', text: 'less than or equal' },
        { value: 'between', text: 'between' },
        { value: 'in', text: 'in list (comma separated)' }
    ];
    operators.forEach(op => {
        const opt = document.createElement('option');
        opt.value = op.value;
        opt.textContent = op.text;
        opSel.appendChild(opt);
    });

    // 3. Inputs container
    const valContainer = document.createElement('div');
    valContainer.className = 'filter-values-container';
    
    const input1 = document.createElement('input');
    input1.type = 'text';
    input1.className = 'form-control';
    input1.placeholder = 'Value';
    valContainer.appendChild(input1);

    // Toggle inputs count dynamically when 'between' operator is chosen
    opSel.addEventListener('change', (e) => {
        valContainer.innerHTML = '';
        if (e.target.value === 'between') {
            const i1 = document.createElement('input');
            i1.type = 'text';
            i1.className = 'form-control';
            i1.placeholder = 'Start value';
            
            const i2 = document.createElement('input');
            i2.type = 'text';
            i2.className = 'form-control';
            i2.placeholder = 'End value';
            
            valContainer.appendChild(i1);
            valContainer.appendChild(i2);
        } else {
            const i1 = document.createElement('input');
            i1.type = 'text';
            i1.className = 'form-control';
            i1.placeholder = e.target.value === 'in' ? 'Val1, Val2, Val3' : 'Value';
            valContainer.appendChild(i1);
        }
    });

    // 4. Remove button
    const remBtn = document.createElement('button');
    remBtn.type = 'button';
    remBtn.className = 'btn-remove-filter';
    remBtn.innerHTML = '✕';
    remBtn.addEventListener('click', () => {
        row.remove();
        if (filtersList.children.length === 0) {
            filtersList.innerHTML = '<span class="placeholder-text">No active filters. Click "+ Add Filter" to filter the dataset.</span>';
        }
    });

    row.appendChild(colSel);
    row.appendChild(opSel);
    row.appendChild(valContainer);
    row.appendChild(remBtn);
    filtersList.appendChild(row);
}

// Assemble filters payload from UI elements
function buildFiltersPayload() {
    const payload = [];
    const rows = filtersList.querySelectorAll('.filter-row');
    rows.forEach(row => {
        const selects = row.querySelectorAll('select');
        const colAlias = selects[0].value;
        const op = selects[1].value;
        const inputs = row.querySelectorAll('.filter-values-container input');
        
        let values = [];
        if (op === 'between') {
            if (inputs[0].value.trim()) values.push(inputs[0].value.trim());
            if (inputs[1].value.trim()) values.push(inputs[1].value.trim());
        } else if (op === 'in') {
            const rawVal = inputs[0].value;
            values = rawVal.split(',').map(s => s.trim()).filter(s => s.length > 0);
        } else {
            if (inputs[0].value.trim()) values.push(inputs[0].value.trim());
        }

        if (values.length > 0) {
            payload.push({
                column_alias: colAlias,
                operator: op,
                values: values
            });
        }
    });
    return payload;
}

// Execute core pagination search
async function executeReportDataQuery() {
    if (!currentReportCode) return;
    showTableLoading();
    
    // Read selections
    const selectedCols = Array.from(columnsContainer.querySelectorAll('input[type="checkbox"]:checked')).map(c => c.value);
    const limit = parseInt(limitSelect.value, 10);
    const filters = buildFiltersPayload();
    
    // Compile Sort Payload
    const sort = [];
    if (sortColumnSelect.value) {
        sort.push({
            column_alias: sortColumnSelect.value,
            direction: sortDirSelect.value
        });
    }

    const payload = {
        selected_columns: selectedCols,
        filters: filters,
        sort: sort,
        pagination: {
            limit: limit,
            offset: currentPageOffset
        }
    };

    try {
        const response = await fetch(`${API_BASE_URL}/reports/${currentReportCode}/data`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (!response.ok) {
            const errBody = await response.json();
            throw new Error(errBody.message || 'Execution error');
        }

        const result = await response.json();
        renderResultsTable(result);
    } catch (err) {
        showErrorInTable(`Query Execution Failed: ${err.message}`);
    }
}

// Render dynamic headers and values dynamically into the table grid
function renderResultsTable(result) {
    const columns = result.metadata.columns || [];
    const data = result.data || [];
    totalRecordsFound = result.metadata.total_records || 0;
    
    // Update Record Count Label
    recordCount.textContent = `${totalRecordsFound} Records`;

    // Render Headers
    const thead = resultsTable.querySelector('thead');
    thead.innerHTML = '';
    if (columns.length === 0) {
        thead.innerHTML = '<tr><th>No fields selected</th></tr>';
        resultsTable.querySelector('tbody').innerHTML = '<tr><td class="table-placeholder">Check columns in the sidebar to project values.</td></tr>';
        paginationFooter.classList.add('disabled');
        return;
    }

    const headerTr = document.createElement('tr');
    columns.forEach(col => {
        const th = document.createElement('th');
        th.textContent = col.display_name;
        headerTr.appendChild(th);
    });
    thead.appendChild(headerTr);

    // Render Rows
    const tbody = resultsTable.querySelector('tbody');
    tbody.innerHTML = '';
    
    if (data.length === 0) {
        const emptyTr = document.createElement('tr');
        const td = document.createElement('td');
        td.className = 'table-placeholder';
        td.colSpan = columns.length;
        td.textContent = 'No matching rows found in the database.';
        emptyTr.appendChild(td);
        tbody.appendChild(emptyTr);
        paginationFooter.classList.add('disabled');
        return;
    }

    data.forEach(row => {
        const tr = document.createElement('tr');
        columns.forEach(col => {
            const td = document.createElement('td');
            const cellVal = row[col.alias];
            
            // Format timestamps cleanly in UI
            if (col.data_type === 'datetime' && cellVal) {
                try {
                    td.textContent = new Date(cellVal).toLocaleString();
                } catch {
                    td.textContent = cellVal;
                }
            } else if (cellVal === null || cellVal === undefined) {
                td.textContent = '-';
                td.style.color = '#cbd5e1';
            } else {
                td.textContent = cellVal;
            }
            tr.appendChild(td);
        });
        tbody.appendChild(tr);
    });

    // Update pagination controls
    paginationFooter.classList.remove('disabled');
    const limit = parseInt(limitSelect.value, 10);
    const startRecord = totalRecordsFound === 0 ? 0 : currentPageOffset + 1;
    let endRecord = currentPageOffset + limit;
    if (endRecord > totalRecordsFound) endRecord = totalRecordsFound;
    
    pageInfo.textContent = `Showing ${startRecord} to ${endRecord} of ${totalRecordsFound} entries`;
    
    prevPageBtn.disabled = currentPageOffset === 0;
    nextPageBtn.disabled = currentPageOffset + limit >= totalRecordsFound;
}

// Download stream bytes dynamically using JS Blob mapping
async function downloadReportFile(format) {
    if (!currentReportCode) return;
    
    // Disable download buttons to prevent spam
    exportExcelBtn.disabled = true;
    exportCSVBtn.disabled = true;
    
    // Read dynamic states
    const selectedCols = Array.from(columnsContainer.querySelectorAll('input[type="checkbox"]:checked')).map(c => c.value);
    const filters = buildFiltersPayload();
    const sort = [];
    if (sortColumnSelect.value) {
        sort.push({
            column_alias: sortColumnSelect.value,
            direction: sortDirSelect.value
        });
    }

    const payload = {
        selected_columns: selectedCols,
        filters: filters,
        sort: sort
    };

    try {
        const response = await fetch(`${API_BASE_URL}/reports/${currentReportCode}/export?format=${format}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (!response.ok) {
            const errBody = await response.json();
            throw new Error(errBody.message || 'File export failed');
        }

        const blob = await response.blob();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.style.display = 'none';
        a.href = url;
        
        // Define file name matching template and type
        const timestamp = new Date().toISOString().slice(0,10);
        a.download = `${currentReportCode}_export_${timestamp}.${format === 'xlsx' ? 'xlsx' : 'csv'}`;
        
        document.body.appendChild(a);
        a.click();
        window.URL.revokeObjectURL(url);
        document.body.removeChild(a);
    } catch (err) {
        alert(`Export Download Failed: ${err.message}`);
    } finally {
        exportExcelBtn.disabled = false;
        exportCSVBtn.disabled = false;
    }
}

// Page Navigation
function handlePrevPage() {
    const limit = parseInt(limitSelect.value, 10);
    currentPageOffset -= limit;
    if (currentPageOffset < 0) currentPageOffset = 0;
    executeReportDataQuery();
}

function handleNextPage() {
    const limit = parseInt(limitSelect.value, 10);
    if (currentPageOffset + limit < totalRecordsFound) {
        currentPageOffset += limit;
        executeReportDataQuery();
    }
}

// UI State loaders helpers
function showTableLoading() {
    const tbody = resultsTable.querySelector('tbody');
    tbody.innerHTML = '<tr><td class="table-placeholder"><div class="spinner">⏳ Loading report data from server...</div></td></tr>';
}

function showErrorInTable(msg) {
    const thead = resultsTable.querySelector('thead');
    thead.innerHTML = '<tr><th>Error occurred</th></tr>';
    
    const tbody = resultsTable.querySelector('tbody');
    tbody.innerHTML = `<tr><td class="table-placeholder" style="color: var(--danger-color); font-weight: 500;">⚠️ ${msg}</td></tr>`;
    recordCount.textContent = '0 Records';
    paginationFooter.classList.add('disabled');
}

function resetTablePlaceholder() {
    const thead = resultsTable.querySelector('thead');
    thead.innerHTML = '<tr><th class="table-placeholder">No template selected. Please choose a report template in the sidebar to begin.</th></tr>';
    
    const tbody = resultsTable.querySelector('tbody');
    tbody.innerHTML = '<tr><td class="table-placeholder">Data will load here.</td></tr>';
    recordCount.textContent = '0 Records';
}
