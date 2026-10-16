# BatchModifyQosVolumes

Modifies disk QoS configurations in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/volumes/batch-modify-qos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --qos.iops
    required    integer    body    Number of read/write operations performed by a disk per second.
  --qos.throughput
    required    integer    body    The amount of data read from and written to a disk per second (unit: MiB/s).
  --volume_ids.[N]
    required    array<string>    body    IDs of the disks whose QoS configurations are to be modified.
```

## Examples

1. Run `hcloud Workspace BatchModifyQosVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchModifyQosVolumes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "qos": {
      "iops": 1,
      "throughput": 1
    },
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchModifyQosVolumes --cli-profile=profileName --cli-jsonInput=request.json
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
