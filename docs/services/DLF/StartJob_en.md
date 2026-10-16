# StartJob

Starting a Job

- Service: DLF (DLF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/jobs/{{job_name}}/start`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_name
    required    string    path    Job name
  --jobParams.[N].name
    optional    string    body    -
  --jobParams.[N].paramType
    optional    string    body    -
  --jobParams.[N].value
    optional    string    body    -
```

## Examples

1. Run `hcloud DLF StartJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF StartJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "jobParams": [
      {
        "name": "value",
        "paramType": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DLF StartJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
