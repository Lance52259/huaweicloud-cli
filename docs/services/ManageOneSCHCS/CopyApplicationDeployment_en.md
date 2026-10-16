# CopyApplicationDeployment

Duplicate details about an application deployment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}/duplicate`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --id
    required    string    path    Indicates the ID of the application deployment.
  --name
    optional    string    body    Indicates the deployment name.
```

## Examples

1. Run `hcloud ManageOneSCHCS CopyApplicationDeployment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CopyApplicationDeployment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value"
  },
  "path": {
    "application_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CopyApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "70a18212-d387-4787-99dc-425e0ee74c16",
  "name": "deployment_copy11"
}
```

## Common Error Codes

No built-in error code data for this service.
