# CreateEnvironment

Creating an Environment in an Application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/applications/{{application_id}}/environments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --deploy_type
    required    integer    body    Specifies the deployment type. The value can be 0 (host) or 1 (kubernetes).
  --name
    required    string    body    Environment name
  --os
    required    string    body    Operating system: windows|linux, which must be the same as that of the host cluster
  --project_id
    required    string    body    Project ID
  --description
    optional    string    body    Environment description
```

## Examples

1. Run `hcloud CodeArtsDeploy CreateEnvironment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CreateEnvironment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "deploy_type": 1,
    "description": "value",
    "name": "value",
    "os": "value",
    "project_id": "value"
  },
  "path": {
    "application_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CreateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Environment ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "140ca97e701d4c4c93c5932d5bdb32ec",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
