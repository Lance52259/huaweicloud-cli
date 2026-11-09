# RunSqlConversion

This API is used to convert SQL statements.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sql-conversion`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_db_type
    required    string    body    Source database type.
  --sql_statement
    required    string    body    SQL statements to be converted.
  --target_db_type
    required    string    body    Target database type. GaussDB Centralized is deprecated.
  --target_db_version
    required    string    body    CAUTION: This parameter must be used with target_db_type to form a valid target database type and version. Currently, the following target database types and versions are supported: GaussDB Centralized-2.0(deprecated), GaussDB Primary/Standby-2.0, RDS for PostgreSQL-11, RDS for PostgreSQL-Enhanced Edition, RDS for MySQL-5.7, and GaussDB(for MySQL)-8.0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UGO RunSqlConversion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UGO RunSqlConversion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "source_db_type": "ORACLE",
    "sql_statement": "string",
    "target_db_type": "RDS for MySQL",
    "target_db_version": 5.7
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UGO RunSqlConversion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_support_conversion
    boolean    Whether the SQL statements can be converted.
  converted_sql_statement
    string    Converted SQL statements.
  unsupported_items.[N].reason
    string    Reasons why the SQL statements cannot be converted.
  unsupported_items.[N].suggestion
    string    Modification suggestions for unsupported statements.
  unsupported_items.[N].line_number
    integer    Line number.
  unsupported_items.[N].position
    integer    Position.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "converted_sql_statement": "create table ugo(col1 NUMERIC(38), col2 VARCHAR);",
  "is_support_conversion": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
