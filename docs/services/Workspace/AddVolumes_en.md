# AddVolumes

Adds desktop disks in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/volumes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_volumes.[N].desktop_id
    optional    string    body    Desktop ID.
  --desktop_volumes.[N].volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --desktop_volumes.[N].volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --desktop_volumes.[N].volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --desktop_volumes.[N].volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --desktop_volumes.[N].volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
```

## Examples

1. Run `hcloud Workspace AddVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AddVolumes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_volumes": [
      {
        "desktop_id": "value",
        "volumes": [
          {
            "iops": 1,
            "kms_id": "value",
            "size": 1,
            "throughput": 1,
            "type": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace AddVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "job_id": "1792d3eb-35c6-4e99-8381-abfc8e02126b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
