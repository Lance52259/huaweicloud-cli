# CreateDataMaskStrategy

This API is used to create a data mask strategy and anonymize the SQL execution result.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/data-mask-strategy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    body    Name of the database
  --name
    required    string    body    Data mask strategy name
  --rules.[N].column_name
    required    string    body    Name of a column.
  --rules.[N].rule_id
    required    string    body    Data mask strategy ID
  --table_name
    required    string    body    Name of the table
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateDataMaskStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateDataMaskStrategy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "string",
    "name": "string",
    "rules": [
      {
        "column_name": "string",
        "rule_id": "string"
      }
    ],
    "table_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateDataMaskStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Data mask strategy name
  strategy_id
    string    UUID of Data mask strategy name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "string",
  "strategy_id": "string"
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
