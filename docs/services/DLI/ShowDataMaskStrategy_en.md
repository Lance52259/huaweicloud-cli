# ShowDataMaskStrategy

Obtaining a data mask strategy

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/data-mask-strategy/{{strategy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --strategy_id
    required    string    path    Unique ID of a data mask strategy.
```

## Examples

```bash
hcloud DLI ShowDataMaskStrategy --cli-profile=profileName --project_id=value --strategy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Creation timestamp.
  database_name
    string    Name of the database
  name
    string    Data mask strategy name
  project_id
    string    Project ID, which is used for resource isolation.
  rules
    array    Column Masking Rules
  rules.column_name
    string    Name of a column.
  rules.create_time
    integer    Creation timestamp.
  rules.rule_id
    string    Data mask strategy ID
  strategy_id
    string    Data mask strategy ID
  table_name
    string    Name of the table
  update_time
    integer    Update Timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "database_name": "string",
  "name": "string",
  "project_id": "string",
  "rules": [
    {
      "column_name": "string",
      "create_time": 0,
      "rule_id": "string"
    }
  ],
  "strategy_id": "string",
  "table_name": "string",
  "update_time": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
