# UpdateEnvironment

This API is used to edit an environment in an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/applications/{{application_id}}/environments/{{environment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
  --description
    optional    string    body    Environment description
  --name
    optional    string    body    Environment name
```

## Examples

1. Run `hcloud CodeArtsDeploy UpdateEnvironment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateEnvironment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "application_id": "value",
    "environment_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy UpdateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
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
  "id": "54e5b8b0d10148cc96142ac9d6c1c1f6",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
