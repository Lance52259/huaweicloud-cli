# QueryTemplateList

Query ECS images by name and OS type.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/templates`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --arch
    optional    string    query    Indicates the architecture type.
  --id
    optional    string    query    Indicates the image id.
  --limit
    optional    integer    query    Indicates the maximum number of items displayed on each page,set this parameter to a non-negative integer.
  --name
    optional    string    query    Indicates the image name.
  --os_type
    optional    string    query    Indicates the OS type.
  --start
    optional    integer    query    Indicates the start number for querying ECS images. The value must be a non-negative integer.
```

## Examples

1. Run `hcloud ManageOneSCHCS QueryTemplateList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryTemplateList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "arch": "value",
    "cloud_infra_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "os_type": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS QueryTemplateList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "arch": "x86",
      "cpu_info": {
        "cpuHotPlug": 0,
        "limit": 0,
        "quantity": 2,
        "reservation": 0,
        "weight": 0
      },
      "description": "",
      "diskdetail": [
        {
          "alloc_type": "1",
          "description": null,
          "indep_disk": null,
          "media_type": null,
          "name": "i-000001AF-vda",
          "quantity": 8,
          "storage_name": null
        }
      ],
      "id": "i-000001AF",
      "memory_info": {
        "limit": 0,
        "memHotPlug": 0,
        "quantity": 4096,
        "reservation": 0,
        "weight": 0
      },
      "name": "EulerOS2.5",
      "os_option": {
        "customized_os_name": null,
        "host_name": null,
        "os_type": null,
        "os_version": null,
        "os_version_desc": null,
        "os_version_num": 0,
        "password": null,
        "support_cpuHotPlug": true,
        "support_customized_name": false,
        "support_memHotPlug": true
      },
      "os_type": "Other",
      "os_version": "other(64 bit) 64bit",
      "type": "public"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
