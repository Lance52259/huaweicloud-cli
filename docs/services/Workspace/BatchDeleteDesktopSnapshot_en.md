# BatchDeleteDesktopSnapshot

Deletes snapshots in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/snapshots/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_ids.[N]
    optional    array<string>    body    Snapshot ID array. A maximum of 100 snapshot IDs are supported.
```

## Examples

1. Run `hcloud Workspace BatchDeleteDesktopSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteDesktopSnapshot --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "snapshot_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteDesktopSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "1792d3eb-35c6-4e99-8381-abfc8e02126b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
