# ImportProject

This API is used to import a PerfTest Project.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/test-suites/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tifile
    required    file    formData    tifile
```

## Examples

1. Run `hcloud CPTS ImportProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS ImportProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "tifile": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS ImportProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    code
  message
    string    message
  project_id
    integer    project_id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "CPTS.00000000",
  "message": "success",
  "project_id": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
