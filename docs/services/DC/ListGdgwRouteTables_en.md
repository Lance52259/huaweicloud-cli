# ListGdgwRouteTables

This API is used to query the route tables for a global DC gateway.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/gdgw/{{gdgw_id}}/routetables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --gdgw_id
    required    string    path    Specifies the global DC gateway ID.
  --address_family
    optional    array    query    Specifies the address family.
  --destination
    optional    array    query    Specifies the destination.
  --ext_fields
    optional    array    query    show response ext-fields
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --nexthop
    optional    array    query    Specifies the next hop ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListGdgwRouteTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListGdgwRouteTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "gdgw_id": "value",
    "project_id": "value"
  },
  "query": {
    "address_family": [
      "value1"
    ],
    "destination": [
      "value1"
    ],
    "ext_fields": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "nexthop": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListGdgwRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  gdgw_routetables.[N].id
    string    Specifies the route ID.
  gdgw_routetables.[N].tenant_id
    string    Specifies the tenant ID.
  gdgw_routetables.[N].gateway_id
    string    Specifies the gateway ID.
  gdgw_routetables.[N].destination
    string    Specifies the subnet the route is destined for.
  gdgw_routetables.[N].nexthop
    string    Specifies the next hop ID.
  gdgw_routetables.[N].obtain_mode
    string    Specifies the route type.
    
    - **customized**: default route
    - **specific**: custom route
    - **bgp**: BGP route
  gdgw_routetables.[N].status
    string    Specifies the route status.
    
    - **ACTIVE**: The route has been delivered.
    - **ERROR**: Failed to deliver the route.
    - **PENDING_CREATE**: The route is to be delivered.
  gdgw_routetables.[N].address_family
    string    Specifies the address family.
    
    - **ipv4**: IPv4 addresses
    - **ipv6**: IPv6 addresses
  gdgw_routetables.[N].description
    string    Describes the route.
  gdgw_routetables.[N].type
    string    Specifies the next hop type.
    - vif_peer: virtual interface peer
    - gdgw: global DC gateway
  total_count
    integer    total record.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gdgw_routetables": [
    {
      "address_family": "ipv4",
      "description": "string",
      "destination": "string",
      "gateway_id": "string",
      "id": "string",
      "nexthop": "string",
      "obtain_mode": "customized",
      "status": "ACTIVE",
      "tenant_id": "string",
      "type": "vif_peer"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string",
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
