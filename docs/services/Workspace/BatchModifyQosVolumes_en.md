# BatchModifyQosVolumes

Modifies disk QoS configurations in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/volumes/batch-modify-qos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchModifyQosVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchModifyQosVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "qos": {
      "iops": 0,
      "throughput": 0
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchModifyQosVolumes --cli-profile=profileName --cli-jsonInput=request.json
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
