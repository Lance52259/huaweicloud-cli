# UpdateSqlJobTemplate

This API is used to update a SQL template.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/sqls/{{sql_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sql_id
    required    string    path    -
  --description
    optional    string    body    Description of an SQL template. This parameter can be left blank.
  --group
    optional    string    body    Group name.
  --sql
    optional    string    body    Updated SQL template text.
  --sql_name
    optional    string    body    Name of the updated SQL template. The name must be unique in the current project.
```

## Examples

1. Run `hcloud DLI UpdateSqlJobTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateSqlJobTemplate --skeleton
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
    "project_id": "value",
    "sql_id": "value"
  }
}
```

```bash
hcloud DLI UpdateSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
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
