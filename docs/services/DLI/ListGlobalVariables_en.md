# ListGlobalVariables

This API is used to query the global variable list.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/variables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned records displayed on each page. The default value is 100.
  --offset
    optional    integer    query    Offset. The default value is 0.
```

## Examples

```bash
hcloud DLI ListGlobalVariables --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of global variables.
  global_vars
    array    Global Variables
  global_vars.create_time
    integer    Creation time. The time is converted to a UTC timestamp.
  global_vars.id
    integer    Global variable ID.
  global_vars.is_sensitive
    boolean    Whether to set a variable as a sensitive variable.
  global_vars.project_id
    string    Project ID
  global_vars.update_time
    integer    Update time. The time is converted to a UTC timestamp.
  global_vars.user_id
    string    User ID
  global_vars.user_name
    string    Username.
  global_vars.var_name
    string    Variable name.
  global_vars.var_value
    string    Variable value.
  is_success
    boolean    Whether the request is successfully executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "global_vars": [
    {
      "create_time": 1566888011125,
      "id": 0,
      "is_sensitive": true,
      "project_id": "string",
      "update_time": 1566888011125,
      "user_id": "string",
      "user_name": "string",
      "var_name": "string",
      "var_value": "string"
    }
  ],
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
