# CreateDatabase

This API is used to add a database.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/databases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    body    Name of the database to be added.
    Notes:
    The default database is a built-in database. You are not allowed to create a database named **default**.
  --description
    optional    string    body    Description of the database to be added.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. The value **0** indicates the default enterprise project. For details about how to set enterprise projects, see the Enterprise Management User Guide.
    Notes:
    Users who have enabled Enterprise Management can set this parameter to bind a specified project.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. Run `hcloud DLI CreateDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateDatabase --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 201)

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
