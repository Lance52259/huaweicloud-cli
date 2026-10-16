# ListVolumeProductInfo

Queries disk product information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/volume/products`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    AZ.
  --volume_type
    optional    string    query    Disk type. Multiple disk types are separated by commas (,):
    - **SATA**: common I/O disk
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
```

## Examples

```bash
hcloud Workspace ListVolumeProductInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volumes.[N].resource_spec_code
    string    Product ID.
  volumes.[N].volume_type
    string    Disk type:
    - **SATA**: common I/O disk
    - **SAS**: high I/O disk
    - **SSD**: ultra-high I/O disk
  volumes.[N].volume_product_type
    string    Product type. The value is **workspace**.
  volumes.[N].resource_type
    string    Resource type.
  volumes.[N].cloud_service_type
    string    Cloud service type.
  volumes.[N].domain_ids.[N]
    array<string>    ID of the dedicated domain supported by the disk.
  volumes.[N].name.[N].language
    string    Language.
  volumes.[N].name.[N].value
    string    Value.
  volumes.[N].status
    string    Product status. The value can be **normal** or **sellout**.
  volumes.[N].iops.resource_spec_code
    string    Product ID.
  volumes.[N].iops.min
    integer    Minimum value.
  volumes.[N].iops.max
    integer    Maximum value.
  volumes.[N].iops.range_by_size
    number    Value range. The value is less than or equal to the result of **rangeBySize** multiplied by **size**.
  volumes.[N].throughput.resource_spec_code
    string    Product ID.
  volumes.[N].throughput.min
    integer    Minimum value.
  volumes.[N].throughput.max
    integer    Maximum value.
  volumes.[N].throughput.range_by_iops
    number    Value range. The value is less than or equal to the result of **rangeByIops** multiplied by **iops**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volumes": [
    {
      "cloud_service_type": "hws.service.type.vdi",
      "iops": {
        "max": 128000,
        "min": 3000,
        "range_by_size": 500,
        "resource_spec_code": "workspace.volume.iops"
      },
      "name": [
        {
          "language": "en-us",
          "value": "Ultra high IO Disk"
        },
        {
          "language": "zh-cn",
          "value": "Ultra-high I/O disk"
        }
      ],
      "resource_spec_code": "workspace.volume.ultrahigh",
      "resource_type": "hws.resource.type.workspace.volume",
      "throughput": {
        "max": 1000,
        "min": 125,
        "range_by_iops": 0.25,
        "resource_spec_code": "workspace.volume.throughput"
      },
      "volume_product_type": "workspace",
      "volume_type": "SSD"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
