# ExportCreationTemplate

This API is used to export a template based on an existing task. (This is an asynchronous operation. You need to call the API for querying the export progress to query the result.)

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/export/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    ID list of tasks to be exported.
```

## Examples

1. Run `hcloud DRS ExportCreationTemplate/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ExportCreationTemplate/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ExportCreationTemplate/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Asynchronous ID.
  status
    string    Status.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "62a055ae-ce03-4232-beb6-46c83b8ef2b2",
  "status": "SUCCESS"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
