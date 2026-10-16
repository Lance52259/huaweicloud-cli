# ModifyVolumeQoS

This API is used to change the IOPS or throughput of an EVS disk.

- Service: EVS (EVS)
- API Version: v2
- Request: `PUT /v5/{{project_id}}/cloudvolumes/{{volume_id}}/qos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
  --qos_modify.iops
    required    integer    body    The new maximum IOPS of the disk. This parameter is supported only for general purpose SSD V2 and extreme SSD V2 disks.Note:To learn the IOPS ranges of general purpose SSD V2 and extreme SSD V2 disks, see the table of EVS performance data in [Disk Types and Performance](https://support.huaweicloud.com/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --qos_modify.throughput
    optional    integer    body    The new maximum throughput of the disk, in the unit of MiB/s. This parameter is supported only for general purpose SSD V2 disks.Note:To learn the throughput range of general purpose SSD V2 disks, see the table of EVS performance data in [Disk Types and Performance](https://support.huaweicloud.com/en-us/productdesc-evs/en-us_topic_0014580744.html).
```

## Examples

```bash
hcloud EVS ModifyVolumeQoS --cli-profile=profileName --project_id=value --volume_id=value --qos_modify.iops=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. \n> \n>\n>To query the job status, see [Querying Task Status] (https://support.huaweicloud.com/en-us/api-evs/evs_04_0054.html)".
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXXX",
    "message": "XXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
