# QueryTemplateList

Query ECS images by name and OS type.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/templates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS QueryTemplateList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryTemplateList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS QueryTemplateList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
