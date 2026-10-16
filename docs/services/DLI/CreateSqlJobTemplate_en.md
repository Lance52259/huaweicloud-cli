# CreateSqlJobTemplate

This API is used to store specified SQL statements for reuse.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/sqls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sql
    required    string    body    New SQL template.
  --sql_name
    required    string    body    Name of the SQL template. The name must be unique in the current project.
  --description
    optional    string    body    Description of the SQL template. The value can be an empty string.
  --group
    optional    string    body    Group name.
```

## Examples

1. Run `hcloud DLI CreateSqlJobTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateSqlJobTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "group": "value",
    "sql": "value",
    "sql_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group
    string    Name of an SQL template group.
  is_success
    boolean    Whether the request is successful.
  message
    string    System prompt. If execution succeeds, the message may be left blank. If the execution fails, the cause of the failure is displayed.
  sql_id
    string    ID of the SQL template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": "string",
  "is_success": true,
  "message": "string",
  "sql_id": "string"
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
