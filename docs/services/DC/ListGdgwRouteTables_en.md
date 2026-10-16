# ListGdgwRouteTables

This API is used to query the route tables for a global DC gateway.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/gdgw/{{gdgw_id}}/routetables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --gdgw_id
    required    string    path    Specifies the global DC gateway ID.
  --address_family.[N]
    optional    array<string>    query    Specifies the address family.
  --destination.[N]
    optional    array<string>    query    Specifies the destination.
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --nexthop.[N]
    optional    array<string>    query    Specifies the next hop ID.
```

## Examples

1. Run `hcloud DC ListGdgwRouteTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListGdgwRouteTables --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "gdgw_id": "value",
    "project_id": "value"
  },
  "query": {
    "address_family.[N]": [
      "value1"
    ],
    "destination.[N]": [
      "value1"
    ],
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "nexthop.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ListGdgwRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  gdgw_routetables
    array    Specifies the route table for the global DC gateway.
  gdgw_routetables.address_family
    string    -
  gdgw_routetables.description
    string    Describes the route.
  gdgw_routetables.destination
    string    Specifies the subnet the route is destined for.
  gdgw_routetables.gateway_id
    string    Specifies the gateway ID.
  gdgw_routetables.id
    string    Specifies the route ID.
  gdgw_routetables.nexthop
    string    Specifies the next hop ID.
  gdgw_routetables.obtain_mode
    string    Specifies the route type.
    
    - **customized**: default route
    - **specific**: custom route
    - **bgp**: BGP route
  gdgw_routetables.status
    string    Specifies the route status.
    
    - **ACTIVE**: The route has been delivered.
    - **ERROR**: Failed to deliver the route.
    - **PENDING_CREATE**: The route is to be delivered.
  gdgw_routetables.tenant_id
    string    Specifies the tenant ID.
  gdgw_routetables.type
    string    Specifies the next hop type.
    - vif_peer: virtual interface peer
    - gdgw: global DC gateway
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
  total_count
    integer    total record.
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
