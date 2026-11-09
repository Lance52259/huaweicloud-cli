# AddDesktopPoolVolumes

Add disks in batches to the desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/volumes/batch-add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID.
  --handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --volumes.[N].id
    optional    string    body    Specifies the disk record ID. This parameter is mandatory when you delete or expand a disk.
  --volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --volumes.[N].kms_id
    optional    string    body    KMS key ID.
  --volumes.[N].size
    optional    integer    body    Disk capacity, in GB. The value must be greater than the current disk capacity.
  --volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace AddDesktopPoolVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AddDesktopPoolVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "handle_type": "ONLY_FOR_EXPAND",
    "volumes": [
      {
        "id": "string",
        "iops": 0,
        "kms_id": "string",
        "size": 0,
        "throughput": 0,
        "type": "string"
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace AddDesktopPoolVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    API response base class, which is used for the response **200** of former APIs and is not included in documents.
  
    object    -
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
