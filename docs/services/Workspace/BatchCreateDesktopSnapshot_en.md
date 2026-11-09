# BatchCreateDesktopSnapshot

Creates snapshots in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/snapshots/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchCreateDesktopSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchCreateDesktopSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_disk_snapshot": {
      "description": "string",
      "name": "string"
    },
    "desktop_ids": [
      {}
    ],
    "disk_type": "SYSTEM_DISK",
    "system_disk_snapshot": {
      "description": "string",
      "name": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchCreateDesktopSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
