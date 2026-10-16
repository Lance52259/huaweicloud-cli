# BatchCreateDesktopSnapshot

Creates snapshots in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/snapshots/batch-create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data_disk_snapshot.description
    optional    string    body    Disk snapshot description.
  --data_disk_snapshot.name
    optional    string    body    Disk snapshot name. The name of a batch operation is in the format of **desktop name** + **disk snapshot name** + **timestamp**.
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID array. A maximum of 100 desktop IDs are supported.
  --disk_type
    optional    string    body    Snapshot type:
    - **SYSTEM_DISK**: system disk
    - **DATA_DISKS**: data disk
    - **ALL**: system disk and data disk
  --system_disk_snapshot.description
    optional    string    body    Disk snapshot description.
  --system_disk_snapshot.name
    optional    string    body    Disk snapshot name. The name of a batch operation is in the format of **desktop name** + **disk snapshot name** + **timestamp**.
```

## Examples

1. Run `hcloud Workspace BatchCreateDesktopSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchCreateDesktopSnapshot --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data_disk_snapshot": {
      "description": "value",
      "name": "value"
    },
    "desktop_ids": [
      {}
    ],
    "disk_type": "value",
    "system_disk_snapshot": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchCreateDesktopSnapshot --cli-profile=profileName --cli-jsonInput=request.json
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
