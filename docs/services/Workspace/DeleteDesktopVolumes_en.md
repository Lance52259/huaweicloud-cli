# DeleteDesktopVolumes

Deletes a data disk from the desktop. The deleted data disk cannot be restored.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/{{desktop_id}}/volumes/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --volume_ids.[N]
    optional    array<string>    body    List of the IDs of data disks to be deleted from the desktop.
```

## Examples

1. Run `hcloud Workspace DeleteDesktopVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteDesktopVolumes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace DeleteDesktopVolumes --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
