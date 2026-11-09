# StartInstanceReduceVolumeAction

This API is used to shrink disk space of a DB instance

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 08 /v3/{{project_id}}/instances/{{instance_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --reduce_volume.is_delay
    required    boolean    body    Whether to delay the change instance specification until the maintenance window.
     Value range:
     - **true**: Delay the change. The instance specification will be change during the specified maintenance window.
     - **false**: Change the instance specification immediately (default value).
  --reduce_volume.size
    required    integer    body    Target storage capacity after scale-down. The storage must be scaled down by at least 10 GB each time and the target storage capacity must be an integer multiple of 10 GB.
    To ensure the normal use of DB instances, a lower limit is set for the storage capacity based on the current storage usage. If the value of this parameter is less than the lower limit, the scale-down will fail. In this case, increase the value of this parameter.
  --reduce_volume.iops
    optional    integer    body    This parameter is mandatory only for disks with the Flexible SSD (GPSSD2) or Extreme SSDV2 (ESSD2) disk type.
    For disks of the Flexible SSD type, the IOPS value ranges from 3000 to 128000. The specific configurable value is limited by the disk size and must be less than or equal to 500 times the disk capacity.
    For disks of the Extreme SSDV2 type, the IOPS value ranges from 100 to 256000. The specific configurable value is limited by the disk size and must be less than or equal to 1000 times the disk capacity.
  --reduce_volume.throughput
    optional    integer    body    This parameter is mandatory only for disks with the Flexible SSD (GPSSD2) disk type.
    For disks of the Flexible SSD type, the throughput value ranges from 125 to 1000 MiB/s. The specific configurable value is limited by the IOPS size and must be less than or equal to IOPS/4.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS StartInstanceReduceVolumeAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartInstanceReduceVolumeAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "reduce_volume": {
      "iops": 3000,
      "is_delay": "true",
      "size": 100,
      "throughput": 125
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS StartInstanceReduceVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
