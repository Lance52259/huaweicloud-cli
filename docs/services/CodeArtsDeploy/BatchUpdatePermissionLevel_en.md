# BatchUpdatePermissionLevel

This API is used to configure the authentication level to project-level or instance-level for applications in batches.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v3/applications/permission-level`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_ids.[N]
    required    array<string>    body    Application ID
  --permission_level
    required    string    body    Application authentication level: instance and project.
  --project_id
    required    string    body    Project ID
```

## Examples

1. Run `hcloud CodeArtsDeploy BatchUpdatePermissionLevel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy BatchUpdatePermissionLevel --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "permission_level": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy BatchUpdatePermissionLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
