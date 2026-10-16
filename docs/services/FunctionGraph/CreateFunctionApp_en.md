# CreateFunctionApp

This API is used to create an application.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/applications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agency_name
    optional    string    body    Agency name.
  --description
    optional    string    body    Description of the application.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --name
    optional    string    body    Application name.
  --params.{*}
    optional    string    body    Template parameters.
  --template_id
    optional    string    body    ID of the template used by the application.
```

## Examples

1. Run `hcloud FunctionGraph CreateFunctionApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateFunctionApp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_name": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "params": {
      "{*}": "value"
    },
    "template_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph CreateFunctionApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  application_id
    string    Application ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "cca14689-2a40-425a-86f8-14556a0fff9c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
