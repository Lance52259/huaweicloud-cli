# CinderListVolumeTypes

This API is used to query EVS disk types.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/types`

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
hcloud EVS CinderListVolumeTypes --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volume_types.[N].id
    string    The disk type ID.
  volume_types.[N].name
    string    The disk type name.
  volume_types.[N].extra_specs.RESKEY:availability_zones
    string    The list of AZs where the disk type is supported. Elements in the list are separated by commas (,).
    If this parameter is not specified, the disk type is supported in all AZs.
  volume_types.[N].extra_specs.availability-zone
    string    The reserved field.
  volume_types.[N].extra_specs.os-vendor-extended:sold_out_availability_zones
    string    The list of AZs where the disk type has been sold out. Elements in the list are separated by commas (,).
  volume_types.[N].extra_specs.volume_backend_name
    string    The reserved field.
  volume_types.[N].extra_specs.HW:availability_zone
    string    The reserved field.
  volume_types.[N].description
    string    The disk type description.
  volume_types.[N].qos_specs_id
    string    The reserved field.
  volume_types.[N].is_public
    boolean    The reserved field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volume_types": [
    {
      "extra_specs": {
        "RESKEY:availability_zones": "az-dc-1,az-dc-2",
        "availability-zone": "az-dc-1",
        "os-vendor-extended:sold_out_availability_zones": "az-dc-2",
        "volume_backend_name": "SAS"
      },
      "id": "6c81c680-df58-4512-81e7-ecf66d160638",
      "is_public": true,
      "name": "SAS"
    },
    {
      "extra_specs": {
        "RESKEY:availability_zones": "az-dc-1,az-dc-2",
        "availability-zone": "az-dc-1",
        "os-vendor-extended:sold_out_availability_zones": "az-dc-2",
        "volume_backend_name": "SATA"
      },
      "id": "ea6e3c13-aac5-46e0-b280-745ed272e662",
      "is_public": true,
      "name": "SATA",
      "qos_specs_id": "585f29d6-7147-42e7-bfb8-ca214f640f6f"
    },
    {
      "extra_specs": {
        "RESKEY:availability_zones": "az-dc-1,az-dc-2",
        "availability-zone": "az-dc-1",
        "os-vendor-extended:sold_out_availability_zones": "az-dc-2",
        "volume_backend_name": "SSD"
      },
      "id": "6f2dee9e-82f0-4be3-ad89-bae605a3d24f",
      "is_public": true,
      "name": "SSD",
      "qos_specs_id": "39b0c29a-308b-4f86-b478-5d3d02a43837"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
