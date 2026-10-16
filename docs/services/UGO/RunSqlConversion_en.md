# RunSqlConversion

This API is used to convert SQL statements.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sql-conversion`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud UGO RunSqlConversion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UGO RunSqlConversion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "source_db_type": "value",
    "sql_statement": "value",
    "target_db_type": "value",
    "target_db_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud UGO RunSqlConversion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
