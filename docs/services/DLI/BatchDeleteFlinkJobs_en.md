# BatchDeleteFlinkJobs

This API is used to delete jobs in any status in batches.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_ids.[N]
    required    array<integer>    body    -
```

## Examples

1. Run `hcloud DLI BatchDeleteFlinkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI BatchDeleteFlinkJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI BatchDeleteFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "is_success": "true",
    "message": "Job deleted."
  },
  {
    "is_success": "true",
    "message": "Job deleted."
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
