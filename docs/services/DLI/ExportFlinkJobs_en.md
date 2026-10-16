# ExportFlinkJobs

This API is used to export a Flink job with a POST request. The request body is in JSON format.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_selected
    required    boolean    body    Whether to export a specified job.
  --obs_dir
    required    string    body    OBS path for storing the exported job file.
  --job_selected.[N]
    optional    array<integer>    body    This parameter indicates the ID set of jobs to be exported if is_selected is set to true. This parameter is mandatory when is_selected is set to true.
```

## Examples

1. Run `hcloud DLI ExportFlinkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ExportFlinkJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_selected": true,
    "job_selected": [
      {}
    ],
    "obs_dir": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI ExportFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Job exported.",
  "zip_files": [
    "obs-test/aggregate_1582677879475.zip"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.29001",
  "error_msg": "Failed for parse obs path"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
