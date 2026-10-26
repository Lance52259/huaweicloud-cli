# ListVirtualGateways

This API is used to query virtual gateways.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/virtual-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies the enterprise project ID for querying instances.
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
  --id.[N]
    optional    array<string>    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --sort_dir.[N]
    optional    array<string>    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --vpc_id.[N]
    optional    array<string>    query    Specifies the VPC ID by which virtual gateways are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListVirtualGateways --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListVirtualGateways --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value",
    "vpc_id.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListVirtualGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  request_id
    string    Specifies the request ID.
  virtual_gateways
    array    Specifies parameters for creating a virtual gateway.
  virtual_gateways.admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  virtual_gateways.bgp_asn
    integer    Specifies the local BGP ASN of the virtual gateway.
  virtual_gateways.description
    string    Provides supplementary information about the virtual gateway.
  virtual_gateways.device_id
    string    Specifies the ID of the device that the virtual interface belongs to.
  virtual_gateways.enterprise_project_id
    string    Specifies the ID of the enterprise project that the virtual gateway belongs to.
  virtual_gateways.enterprise_router_id
    string    Specifies the ID of the enterprise router that the virtual gateway is attached to.
  virtual_gateways.id
    string    Specifies the virtual gateway ID.
  virtual_gateways.local_ep_group
    array    Specifies the IPv4 subnets connected by the virtual gateway, which is usually the CIDR blocks of a VPC.
  virtual_gateways.local_ep_group_ipv6
    array    Specifies the IPv6 subnets connected by the virtual gateway, which is usually the CIDR blocks of a VPC. This is a reserved field.
  virtual_gateways.name
    string    Specifies the virtual gateway name.
  virtual_gateways.public_border_group
    string    Specifies the public border group of the AZ, indicating whether the site is a HomeZones site.
  virtual_gateways.redundant_device_id
    string    Specifies the ID of the redundant device.
  virtual_gateways.status
    string    Specifies the virtual gateway status, which can be **ACTIVE**, **DOWN**, **BUILD**, **ERROR**, **PENDING_CREATE**, **PENDING_UPDATE**, or **PENDING_DELETE**.
  virtual_gateways.tags
    array    Specifies the tags.
  virtual_gateways.tags.key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  virtual_gateways.tags.value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  virtual_gateways.tenant_id
    string    Specifies the ID of the project that the instance belongs to.
  virtual_gateways.type
    string    Specifies the virtual gateway type. The value can only be **default**.
  virtual_gateways.vpc_id
    string    Specifies the ID of the VPC connected by the virtual gateway.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string",
  "virtual_gateways": [
    {
      "admin_state_up": true,
      "bgp_asn": 64513,
      "description": "My virtualGateway for prod",
      "device_id": "string",
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "61fa53c9-4446-4ebd-89b9-11a52b653a9c",
      "id": "string",
      "local_ep_group": [
        "192.168.1.0/24"
      ],
      "local_ep_group_ipv6": [
        "string"
      ],
      "name": "vgw-192",
      "public_border_group": "string",
      "redundant_device_id": "string",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "32f7402e18154ce5861c9989df956394",
      "type": "default",
      "vpc_id": "2987769e-5e71-4e23-b69f-6fa1af39dc00"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
