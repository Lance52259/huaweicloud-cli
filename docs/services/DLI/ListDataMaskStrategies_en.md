# ListDataMaskStrategies

This API is used to obtain data mask strategies in batches.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/data-mask-strategy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    optional    string    query    Name of the database.
  --limit
    optional    integer    query    Number of single pages
  --name
    optional    string    query    Data mask strategy name
  --offset
    optional    integer    query    Paging offset
  --table_name
    optional    string    query    name of the table
```

## Examples

1. Run `hcloud DLI ListDataMaskStrategies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListDataMaskStrategies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "table_name": "value"
  }
}
```

```bash
hcloud DLI ListDataMaskStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  strategies
    array    Response body of ListDataMaskStrategiesResponseBody
  strategies.create_time
    integer    Creation timestamp.
  strategies.database_name
    string    Name of the database
  strategies.name
    string    Data mask strategy name
  strategies.project_id
    string    Project ID, which is used for resource isolation.
  strategies.rules
    array    Column Masking Rules
  strategies.rules.column_name
    string    Name of a column.
  strategies.rules.create_time
    integer    Creation timestamp.
  strategies.rules.rule_id
    string    Data mask strategy ID
  strategies.strategy_id
    string    Data mask strategy ID
  strategies.table_name
    string    Name of the table
  strategies.update_time
    integer    Update Timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "strategies": [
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
  ]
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
