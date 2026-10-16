# CreateApp

This API is used to create an application.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    body    Application name.
  --subnet_id
    required    string    body    ID of the VPC subnet to which the application belongs.
  --subnet_name
    required    string    body    Name of the VPC subnet to which the application belongs.
  --vpc_id
    required    string    body    ID of the VPC to which the application belongs.
  --vpc_name
    required    string    body    Name of the VPC to which the application belongs.
  --description
    optional    string    body    Application description.
```

## Examples

1. Run `hcloud CPCS CreateApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS CreateApp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_name": "value",
    "description": "value",
    "subnet_id": "value",
    "subnet_name": "value",
    "vpc_id": "value",
    "vpc_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPCS CreateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    ID of the created application.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
