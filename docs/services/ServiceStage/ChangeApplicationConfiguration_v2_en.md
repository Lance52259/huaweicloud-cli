# ChangeApplicationConfiguration

This API is used to modify application configurations.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cas/applications/{{application_id}}/configuration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --configuration.env.[N].name
    required    string    body    Name of the environment variable.
  --configuration.env.[N].value
    required    string    body    Value of the environment variable.
  --environment_id
    required    string    body    Environment ID.
```

## Examples

1. Run `hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configuration": {
      "env": [
        {
          "name": "value",
          "value": "value"
        }
      ]
    },
    "environment_id": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  application_id
    string    Application ID.
  configuration
    object    Application configurations.
  configuration.env
    array    Environment variables of the application component.
  configuration.env.name
    string    Name of the environment variable.
  configuration.env.value
    string    Value of the environment variable.
  environment_id
    string    Environment ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "fdd7889d-eef8-4db1-befc-7037b02d949e",
  "configuration": {
    "env": [
      {
        "name": "app-env",
        "value": "env"
      }
    ]
  },
  "environment_id": "0fa75dfe-0d32-4bc1-848b-8008cf3f2567"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
