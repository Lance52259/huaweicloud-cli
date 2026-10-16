# ExecuteLoginConnectionNew

Login operation

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/login-actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --login.username
    optional    string    body    Username for logging into the database
  --logout.username
    optional    string    body    username
  --retry_login.is_save_password
    optional    boolean    body    Whether to save password
  --retry_login.password
    optional    string    body    Password
  --retry_login.username
    optional    string    body    Username for logging into the database
```

## Examples

1. Run `hcloud DAS ExecuteLoginConnectionNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExecuteLoginConnectionNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "login": {
      "username": "value"
    },
    "logout": {
      "username": "value"
    },
    "retry_login": {
      "is_save_password": true,
      "password": "value",
      "username": "value"
    }
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExecuteLoginConnectionNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
