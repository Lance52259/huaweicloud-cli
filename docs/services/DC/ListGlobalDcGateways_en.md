# ListGlobalDcGateways

This API is used to query the global DC gateway list. Pagination query is recommended. The **marker** and **limit** parameters are used for pagination query. The two parameters take effect only when they are used together.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/global-dc-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cloud_connection_id.[N]
    optional    array<string>    query    Specifies the cloud connection ID.
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies the enterprise project ID for querying instances.
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
  --global_center_network_id.[N]
    optional    array<string>    query    Specifies the central network ID.
  --id.[N]
    optional    array<string>    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --name.[N]
    optional    array<string>    query    Specifies the resource name for querying instances. You can specify multiple names.
  --site_network_id.[N]
    optional    array<string>    query    Specifies the site network ID.
  --sort_dir.[N]
    optional    array<string>    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --status.[N]
    optional    array<string>    query    Specifies the status by which instances are filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListGlobalDcGateways --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListGlobalDcGateways --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_connection_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "global_center_network_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "site_network_id.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListGlobalDcGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  global_dc_gateways
    array    Lists the global DC gateways.
  global_dc_gateways.address_family
    string    Specifies the IP address family of the global DC gateway.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: Both IPv4 and IPv6 are supported.
  global_dc_gateways.admin_state_up
    boolean    Specifies the administrative status of the global DC gateway.
    
    - **true**: The global DC gateway is available.
    - **false**: The global DC gateway is frozen.
  global_dc_gateways.available_peer_link_count
    integer    Specifies the number of peer links that can be created for a global DC gateway.
  global_dc_gateways.bgp_asn
    integer    Specifies the BGP ASN of the global DC gateway.
  global_dc_gateways.created_time
    string    Specifies the time when the global DC gateway was created.
  global_dc_gateways.current_peer_link_count
    integer    Specifies the number of peer links allowed on a global DC gateway, indicating the number of enterprise routers that the global DC gateway can be attached to.
  global_dc_gateways.description
    string    Provides supplementary information about the global DC gateway.
  global_dc_gateways.enterprise_project_id
    string    Specifies the ID of the enterprise project that the global DC gateway belongs to.
  global_dc_gateways.global_center_network_id
    string    Specifies the ID of the central network that the global DC gateway is added to.
  global_dc_gateways.id
    string    Specifies the global DC gateway ID.
  global_dc_gateways.locales
    string    -
  global_dc_gateways.locales.en_us
    string    Specifies the region name in English.
  global_dc_gateways.locales.zh_cn
    string    Specifies the region name in Chinese.
  global_dc_gateways.location_name
    string    Specifies the location where the underlying device of the global DC gateway is deployed.
  global_dc_gateways.name
    string    Specifies the name of the global DC gateway.
  global_dc_gateways.reason
    string    Specifies the cause of the failure to create the global DC gateway.
  global_dc_gateways.region_id
    string    Specifies the region of the global DC gateway.
  global_dc_gateways.status
    string    -
  global_dc_gateways.tags
    array    Specifies the tag added to the global DC gateway.
  global_dc_gateways.tags.key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  global_dc_gateways.tags.value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  global_dc_gateways.tenant_id
    string    Specifies the project ID.
  global_dc_gateways.updated_time
    string    Specifies the time when the global DC gateway was updated.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "global_dc_gateways": [
    {
      "address_family": "ipv4",
      "admin_state_up": true,
      "available_peer_link_count": "5",
      "bgp_asn": "65001",
      "created_time": "2022-04-27T01:54:50.632Z",
      "current_peer_link_count": "2",
      "description": "global-dc-gateway-to-bj-region",
      "enterprise_project_id": "3cc6930f-f1d1-4172-a572-336eac9d2689",
      "global_center_network_id": "9ee69ef0-f1d1-4172-a572-336eac9d2689",
      "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
      "locales": {
        "en_us": "hangzhou-Odin",
        "zh_cn": "Hangzhou Odin"
      },
      "location_name": "Beijing-Zhongjin",
      "name": "global-dc-gateway-name",
      "reason": "global-dc-gateway-to-bj-region",
      "region_id": "cn-north4",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "cef6293371db41929ffd7459d5fd6e01",
      "updated_time": "2022-04-28T01:54:50.632Z"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "4ad3ef5a-5598-49ba-ab91-7c488cfe5723"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
