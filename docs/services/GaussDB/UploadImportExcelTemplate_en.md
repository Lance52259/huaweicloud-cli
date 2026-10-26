# UploadImportExcelTemplate

This API is used to import and verify an Excel file for data synchronization.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/htap/template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Standard HTAP instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --file
    required    file    formData    **Definition**
    
    File to be imported.
    
    **Constraints**
    
    The file must be in Excel format.
    
    **Range**
    
    .xlsx file
    
    **Default Value**
    
    N/A
  --selected_dbs
    required    string    formData    **Definition**
    
    Names of the selected databases, which are separated by commas (,).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --template_type
    required    string    formData    **Definition**
    
    Template type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    **import_async**: Excel file
    
    **Default Value**
    
    N/A
  --database_scope
    optional    string    formData    **Definition**
    
    Database synchronization scope.
    
    **Constraints**
    
    Instance-level synchronization must be selected.
    
    **Range**
    
    - **true**: all databases
    - **false**: some databases
    
    **Default Value**
    
    false
  --is_instance_level
    optional    string    formData    **Definition**
    
    Whether the synchronization is at the instance level.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: The synchronization is at the instance level.
    - **false**: The synchronization is not at the instance level.
    
    **Default Value**
    
    false
  --is_support_regexp
    optional    string    formData    **Definition**
    
    Whether regular expressions are supported.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: Regular expressions are supported.
    - **false**: Regular expressions are not supported.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UploadImportExcelTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UploadImportExcelTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "database_scope": "value",
    "file": "path/to/file",
    "is_instance_level": "value",
    "is_support_regexp": "value",
    "selected_dbs": "value",
    "template_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB UploadImportExcelTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    **Definition**
    
    Whether the Excel file is successfully imported.
    
    **Range**
    
    - **true**: The Excel file is successfully imported.
    - **false**: The Excel file failed to be imported.
  processed_rows
    integer    **Definition**
    
    Number of processed rows.
    
    **Range**
    
    N/A
  error_tables.[N].message
    string    **Definition**
    
    Information about objects that failed to be imported from the Excel file.
    
    **Range**
    
    N/A
  error_tables.[N].database_name
    string    **Definition**
    
    Name of the database that failed to be imported from the Excel file.
    
    **Range**
    
    N/A
  error_tables.[N].table_name
    string    **Definition**
    
    Name of the table that failed to be imported from the Excel file.
    
    **Range**
    
    N/A
  error_tables.[N].row_number
    integer    **Definition**
    
    Number of the row that failed to be imported from the Excel file.
    
    **Range**
    
    N/A
  error_tables.[N].full_description
    string    **Definition**
    
    Error message displayed when the Excel file failed to be imported.
    
    **Range**
    
    N/A
  success_tables.[N].db_name
    string    **Definition**
    
    Name of the database that is successfully imported from the Excel file.
    
    **Range**
    
    N/A
  success_tables.[N].table_name
    string    **Definition**
    
    Name of the table that is successfully imported from the Excel file.
    
    **Range**
    
    N/A
  success_tables.[N].config_name
    string    **Definition**
    
    Configuration of the table that is successfully imported from the Excel file.
    
    **Range**
    
    N/A
  success_tables.[N].row_number
    integer    **Definition**
    
    Number of the row that is successfully imported from the Excel file.
    
    **Range**
    
    N/A
  success_tables.[N].full_table_name
    string    **Definition**
    
    Full name of the table that is successfully imported from the Excel file.
    
    **Range**
    
    N/A
  success_tables.[N].valid
    boolean    **Definition**
    
    Whether information in the Excel file is valid.
    
    **Range**
    
    - **true**: The information is valid.
    - **false**: The information is invalid.
  error_count
    integer    **Definition**
    
    Number of rows that failed to be imported from the Excel file.
    
    **Range**
    
    N/A
  success_count
    integer    **Definition**
    
    Number of rows that are successfully imported from the Excel file.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_count": 0,
  "error_tables": [],
  "processed_rows": 6,
  "success": true,
  "success_count": 6,
  "success_tables": [
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.group_mapping_rules",
      "row_number": 3,
      "table_name": "group_mapping_rules",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.plan_directives",
      "row_number": 4,
      "table_name": "plan_directives",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.resource_plans",
      "row_number": 5,
      "table_name": "resource_plans",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.tenant",
      "row_number": 6,
      "table_name": "tenant",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.tenant_db",
      "row_number": 7,
      "table_name": "tenant_db",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.tenant_resource_configs",
      "row_number": 8,
      "table_name": "tenant_resource_configs",
      "valid": true
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
