# ListDesktopSnapshot

Queries snapshots.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/snapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --create_type
    optional    string    query    Snapshot creation method:
    - **AUTO**: automatically created in a scheduled task
    - **MANUALLY**: manually created
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_ids
    optional    array<string>    query    List of desktop IDs.
  --desktop_name
    optional    string    query    Desktop name.
  --desktop_names
    optional    array<string>    query    List of desktop names.
  --disk_type
    optional    string    query    Snapshot type:
    - **SYSTEM_DISK**: system disk
    - **DATA_DISKS**: data disk
    - **ALL**: system disk and data disk
  --limit
    optional    integer    query    Used for pagination query. The value ranges from 1 to 1,000 (default).
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --snapshot_name
    optional    string    query    Snapshot name.
  --snapshot_names
    optional    array<string>    query    List of snapshot names.
  --sort_field
    optional    string    query    Sorting field, which must be used together with **sort_type**.
    - **create_time**: creation time
    - **snapshot_name**: snapshot name
  --sort_type
    optional    string    query    Sorting type, which defaults to ascending order. This parameter must be used together with **sort_field**.
    - **ASC**: ascending order
    - **DESC**: descending order
  --status
    optional    string    query    Snapshot status:
    - **creating**: being created
    - **restoring**: being restored
    - **create_success**: created
    - **create_failed**: creation failed
    - **restore_success**: restored
    - **restore_failed**: restoration failed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_type": "value",
    "desktop_id": "value",
    "desktop_ids": [
      "value1"
    ],
    "desktop_name": "value",
    "desktop_names": [
      "value1"
    ],
    "disk_type": "value",
    "limit": 1,
    "offset": 1,
    "snapshot_name": "value",
    "snapshot_names": [
      "value1"
    ],
    "sort_field": "value",
    "sort_type": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desktop_snapshots.[N].snapshot_id
    string    Desktop snapshot ID.
  desktop_snapshots.[N].snapshot_name
    string    Desktop snapshot record name.
  desktop_snapshots.[N].desktop_id
    string    ID of the desktop corresponding to the snapshot.
  desktop_snapshots.[N].desktop_name
    string    Name of the desktop corresponding to the snapshot.
  desktop_snapshots.[N].desktop_sid
    string    SID of the desktop corresponding to the snapshot.
  desktop_snapshots.[N].desktop_pool_id
    string    ID of the desktop pool corresponding to the snapshot.
  desktop_snapshots.[N].is_system_disk
    boolean    Disk type corresponding to the snapshot. The value **true** indicates the system disk, and the value **false** indicates the data disk.
  desktop_snapshots.[N].status
    string    Snapshot status:
    - **creating**: being created
    - **restoring**: being restored
    - **create_success**: created
    - **create_failed**: creation failed
    - **restore_success**: restored
    - **restore_failed**: restoration failed
  desktop_snapshots.[N].process
    integer    Snapshot task progress. The value ranges from 0 to 100, or is **null**. **null** indicates that there is no task on the snapshot. The value from 0 to 100 indicates the task progress percentage.
  desktop_snapshots.[N].description
    string    Snapshot description.
  desktop_snapshots.[N].create_time
    string    Snapshot creation time (UTC time, yyyy-MM-dd'T'HH:mm:ss'Z).'
  desktop_snapshots.[N].create_type
    string    Snapshot creation method:
    - **AUTO**: automatically created in a scheduled task
    - **MANUALLY**: manually created
  desktop_snapshots.[N].last_restore_time
    string    Latest snapshot restoration time (UTC time, yyyy-MM-dd'T'HH:mm:ss'Z). '
  desktop_snapshots.[N].restore_fail_reason
    string    Snapshot restoration failure cause.
  total_count
    integer    Total number of desktop snapshots.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_snapshots": [
    {
      "create_time": "2024-04-20T08:36:16Z",
      "create_type": "MANUALLY",
      "description": "Description.",
      "desktop_id": "7163a7ba-fc09-4238-ab73-0689ea7f54c3",
      "desktop_name": "xzx03",
      "desktop_sid": "22ad6780-3236-4838-b509-8068d254e9de",
      "is_system_disk": true,
      "snapshot_id": "eed156d9-02a5-46f5-8eb1-54f09ab9fbae",
      "snapshot_name": "sys0420_xzx03_1713602176593",
      "status": "create_success"
    },
    {
      "create_time": "2024-04-20T06:50:11Z",
      "create_type": "AUTO",
      "description": "Description.",
      "desktop_id": "a3e8d0d0-79df-413d-a327-d702a4fb2e15",
      "desktop_name": "AA",
      "desktop_sid": "1346b13d-d3e4-4965-bfb4-5bb880bf7dbf",
      "is_system_disk": false,
      "snapshot_id": "a7e996da-20db-4de8-8aff-4c8e4c6d5ed3",
      "snapshot_name": "AUTOCREATED_AA_1713595811910",
      "status": "create_success"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
