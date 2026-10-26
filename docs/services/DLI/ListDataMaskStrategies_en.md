# ListDataMaskStrategies

This API is used to obtain data mask strategies in batches.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/data-mask-strategy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListDataMaskStrategies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListDataMaskStrategies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListDataMaskStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
