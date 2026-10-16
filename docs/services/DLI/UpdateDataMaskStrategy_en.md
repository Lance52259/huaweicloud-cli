# UpdateDataMaskStrategy

This API is used to data mask strategy and anonymize the SQL execution result.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/data-mask-strategy/{{strategy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --strategy_id
    required    string    path    Unique ID of an interception rule.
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

1. Run `hcloud DLI UpdateDataMaskStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateDataMaskStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "name": "value",
    "rules": [
      {
        "column_name": "value",
        "rule_id": "value"
      }
    ],
    "table_name": "value"
  },
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  }
}
```

```bash
hcloud DLI UpdateDataMaskStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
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
