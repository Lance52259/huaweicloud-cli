# NovaListFlavorsDetails

This API is used to query details about ECS flavors.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/flavors/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --limit
    optional    integer    query    Specifies the upper limit on the number of returned server groups. The maximum value is 1000.
  --marker
    optional    string    query    Specifies the ID of the last flavor on each page as the paging marker.
  --minDisk
    optional    integer    query    Specifies the minimum disk specification in the unit of GB. Only the ECSs with the disk specification greater than or equal to the minimum specification can be queried.
  --minRam
    optional    integer    query    Specifies the minimum RAM in the unit of MB. Only the ECSs with the RAM specification greater than or equal to the minimum specification can be queried.
  --sort_dir
    optional    string    query    Specifies the ascending (asc) or descending (desc) sorting. Options: asc and desc
  --sort_key
    optional    string    query    Indicates a sorting field, the default value of which is flavorid. The value of this parameter can also be name, memory_mb, vcpus, root_gb, or flavorid.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaListFlavorsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaListFlavorsDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "minDisk": 1,
    "minRam": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaListFlavorsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].id
    string    Specifies the ID of the ECS flavor.
  flavors.[N].name
    string    Specifies the name of the ECS flavor.
  flavors.[N].vcpus
    integer    Specifies the number of vCPUs in the ECS flavor.
  flavors.[N].ram
    integer    Specifies the memory size (MB) in the ECS flavor.
  flavors.[N].disk
    integer    Specifies the system disk size in the ECS flavor.
    
    This parameter has not been used. Its default value is 0.
  flavors.[N].swap
    string    Specifies the swap partition size required by the ECS flavor.
    
    This parameter has not been used. Its default value is "".
  flavors.[N].OS-FLV-EXT-DATA:ephemeral
    integer    Specifies the temporary disk size. This is an extended attribute.
    
    This parameter has not been used. Its default value is 0.
  flavors.[N].OS-FLV-DISABLED:disabled
    boolean    Specifies whether the ECS flavor has been disabled. This is an extended attribute.
    
    This parameter has not been used. Its default value is false.
  flavors.[N].rxtx_factor
    number    Specifies the ratio of the available network bandwidth to the network hardware bandwidth of the ECS.
    
    This parameter has not been used. Its default value is 1.0.
  flavors.[N].os-flavor-access:is_public
    boolean    Specifies whether a flavor is available to all tenants. This is an extended attribute.
    
    true: indicates that a flavor is available to all tenants.
    false: indicates that a flavor is available only to certain tenants.
    Default value: true
  flavors.[N].links.[N].href
    string    Specifies the links of the corresponding resources.
  flavors.[N].links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  flavors_links.[N].href
    string    Provides the corresponding shortcut link.
  flavors_links.[N].rel
    string    Specifies the shortcut link marker name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "disk": 0,
      "id": "c3.2xlarge.2",
      "links": [
        {
          "href": "https://compute.region.xxx.com/v2.1/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.2",
          "rel": "self"
        },
        {
          "href": "https://compute.region.xxx.com/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.2",
          "rel": "bookmark"
        }
      ],
      "name": "c3.2xlarge.2",
      "os-flavor-access:is_public": true,
      "ram": 16384,
      "rxtx_factor": 1,
      "swap": "",
      "vcpus": 8
    },
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "disk": 0,
      "id": "c3.2xlarge.4",
      "links": [
        {
          "href": "https://compute.region.xxx.com/v2.1/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.4",
          "rel": "self"
        },
        {
          "href": "https://compute.region.xxx.com/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.4",
          "rel": "bookmark"
        }
      ],
      "name": "c3.2xlarge.4",
      "os-flavor-access:is_public": true,
      "ram": 32768,
      "rxtx_factor": 1,
      "swap": "",
      "vcpus": 8
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
