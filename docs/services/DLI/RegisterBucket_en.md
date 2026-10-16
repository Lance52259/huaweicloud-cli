# RegisterBucket

This API is used to grant DLI the permission to access OBS buckets for saving job checkpoints and run logs.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/dli/obs-authorize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --obs_buckets.[N]
    required    array<string>    body    -
```

## Examples

1. Run `hcloud DLI RegisterBucket --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RegisterBucket --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "obs_buckets": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RegisterBucket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The following OBS buckets are authorized: bucket1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.19005",
  "error_msg": "The request contains the names of authorized OBS buckets. Filter out the authorized OBS buckets first."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
