# AddDesktopVolumes

Adds disks to a single desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/{{desktop_id}}/volumes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --volumes.[N].size
    required    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --volumes.[N].type
    required    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace AddDesktopVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AddDesktopVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": "string",
    "volumes": [
      {
        "iops": 0,
        "kms_id": "string",
        "size": 0,
        "throughput": 0,
        "type": "string"
      }
    ]
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace AddDesktopVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for adding a disk.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
