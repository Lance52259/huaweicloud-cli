# ListVolumeType

Queries available disk types.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/volume-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud WorkspaceApp ListVolumeType --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volume_types.[N].resource_spec_code
    string    Resource specification code.
  volume_types.[N].volume_type
    string    Disk type:
    - **SSD**: ultra-high I/O disk
    - **SAS**: high I/O disk
  volume_types.[N].volume_product_type
    string    Disk type.
    - **workspace**
  volume_types.[N].resource_type
    string    Resource type.
    -**hws.resource.type.workspace.volume**: Workspace desktop disk
    -**hws.resource.type.workspace.desktop**: Workspace desktop
    -**hws.resource.type.workspace.appstream**: Workspace Application Streaming
    -**hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session
  volume_types.[N].cloud_service_type
    string    Code of the cloud service type to which the resource belongs.
    - hws.service.type.vdi
    - hws.service.type.marketplace
  volume_types.[N].name.[N].{*}
    string    Chinese and English names of the disk.
  volume_types.[N].volume_type_extra_specs.availability_zone
    string    AZ of the disk type.
  volume_types.[N].volume_type_extra_specs.sold_out_availability_zone
    string    AZs of sold-out disks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volume_types": [
    {
      "cloud_service_type": "hws.service.type.vdi",
      "name": [
        {
          "language": "en-us",
          "value": "High IO Disk"
        },
        {
          "language": "zh-cn",
          "value": "High I/O Disk"
        }
      ],
      "resource_spec_code": "workspace.volume.high",
      "resource_type": "hws.resource.type.workspace.volume",
      "volume_product_type": "workspace",
      "volume_type": "SAS",
      "volume_type_extra_specs": {
        "availability_zone": "cn-north-5b,cn-north-5c,cn-north-5a",
        "sold_out_availability_zone": ""
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
