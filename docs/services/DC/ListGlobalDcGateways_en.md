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
  --cloud_connection_id
    optional    array    query    Specifies the cloud connection ID.
  --enterprise_project_id
    optional    array    query    Specifies the enterprise project ID for querying instances.
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --global_center_network_id
    optional    array    query    Specifies the central network ID.
  --id
    optional    array    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --name
    optional    array    query    Specifies the resource name for querying instances. You can specify multiple names.
  --site_network_id
    optional    array    query    Specifies the site network ID.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --status
    optional    array    query    Specifies the status by which instances are filtered.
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
    "cloud_connection_id": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "global_center_network_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "name": [
      "resourceA"
    ],
    "site_network_id": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ],
    "status": [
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
  global_dc_gateways.[N].id
    string    Specifies the global DC gateway ID.
  global_dc_gateways.[N].tenant_id
    string    Specifies the project ID.
  global_dc_gateways.[N].name
    string    Specifies the name of the global DC gateway.
  global_dc_gateways.[N].description
    string    Provides supplementary information about the global DC gateway.
  global_dc_gateways.[N].reason
    string    Specifies the cause of the failure to create the global DC gateway.
  global_dc_gateways.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that the global DC gateway belongs to.
  global_dc_gateways.[N].global_center_network_id
    string    Specifies the ID of the central network that the global DC gateway is added to.
  global_dc_gateways.[N].bgp_asn
    integer    Specifies the BGP ASN of the global DC gateway.
  global_dc_gateways.[N].region_id
    string    Specifies the region of the global DC gateway.
  global_dc_gateways.[N].location_name
    string    Specifies the location where the underlying device of the global DC gateway is deployed.
  global_dc_gateways.[N].locales.en_us
    string    Specifies the region name in English.
  global_dc_gateways.[N].locales.zh_cn
    string    Specifies the region name in Chinese.
  global_dc_gateways.[N].current_peer_link_count
    integer    Specifies the number of peer links allowed on a global DC gateway, indicating the number of enterprise routers that the global DC gateway can be attached to.
  global_dc_gateways.[N].available_peer_link_count
    integer    Specifies the number of peer links that can be created for a global DC gateway.
  global_dc_gateways.[N].tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  global_dc_gateways.[N].tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  global_dc_gateways.[N].admin_state_up
    boolean    Specifies the administrative status of the global DC gateway.
    
    - **true**: The global DC gateway is available.
    - **false**: The global DC gateway is frozen.
  global_dc_gateways.[N].status
    string    Specifies the status of the global DC gateway.- **DOWN**: The global DC gateway is faulty.- **PENDING_UPDATE**: The global DC gateway is being updated.- **ACTIVE**: The global DC gateway is available.- **ERROR**: An error occurred.
  global_dc_gateways.[N].created_time
    string    Specifies the time when the global DC gateway was created.
  global_dc_gateways.[N].updated_time
    string    Specifies the time when the global DC gateway was updated.
  global_dc_gateways.[N].address_family
    string    Specifies the IP address family of the global DC gateway.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: Both IPv4 and IPv6 are supported.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "global_dc_gateways": [
    "string"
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
