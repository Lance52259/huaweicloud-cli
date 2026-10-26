# UpdateVgwRouteTable

Supporting operation:ADD、DELETE、MODIFY
CAUTION:Only one operation support in once.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/vgw/{{vgw_id}}/routetables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vgw_id
    required    string    path    vgw_id
  --dry_run
    optional    boolean    body    Specifies whether dry run is allowed.
  --vgw_routetable
    optional    object    body    -
  --vgw_routetable.add_routes.[N]
    optional    object    body    Specifies the routes to be added.
  --vgw_routetable.add_routes.[N].description
    optional    string    body    Provides supplementary information about the route.
  --vgw_routetable.add_routes.[N].destination
    optional    string    body    Specifies the subnet the route is destined for.
  --vgw_routetable.add_routes.[N].nexthop
    optional    string    body    Specifies the next hop ID.
  --vgw_routetable.add_routes.[N].type
    optional    string    body    Specifies the next hop type.
    
    - **vif_peer**: virtual interface peer
    - **vpc**: VPC
    - **vgw**: virtual gateway
  --vgw_routetable.del_routes.[N]
    optional    object    body    Specifies the routes to be deleted.
  --vgw_routetable.del_routes.[N].destination
    optional    string    body    Specifies the subnet the route is destined for.
  --vgw_routetable.del_routes.[N].nexthop
    optional    string    body    Specifies the next hop ID.
  --vgw_routetable.del_routes.[N].type
    optional    string    body    Specifies the next hop type.
    
    - **vif_peer**: virtual interface peer
    - **vpc**: VPC
    - **vgw**: virtual gateway
  --vgw_routetable.update_routes.[N]
    optional    object    body    Specifies the routes to be updated. Only the additional information about the routes can be updated. The routes will not be updated for the switch.
  --vgw_routetable.update_routes.[N].description
    optional    string    body    Provides supplementary information about the route.
  --vgw_routetable.update_routes.[N].destination
    optional    string    body    Specifies the subnet the route is destined for.
  --vgw_routetable.update_routes.[N].nexthop
    optional    string    body    Specifies the next hop ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC UpdateVgwRouteTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateVgwRouteTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "vgw_routetable": {
      "add_routes": [
        {
          "description": "value",
          "destination": "value",
          "nexthop": "value",
          "type": "value"
        }
      ],
      "del_routes": [
        {
          "destination": "value",
          "nexthop": "value",
          "type": "value"
        }
      ],
      "update_routes": [
        {
          "description": "value",
          "destination": "value",
          "nexthop": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC UpdateVgwRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  vgw_routetable
    array    Specifies the virtual gateway route table.
  vgw_routetable.type
    string    -
  vgw_routetable.address_family
    string    -
  vgw_routetable.description
    string    Describes the route.
  vgw_routetable.destination
    string    Specifies the subnet the route is destined for.
  vgw_routetable.gateway_id
    string    Specifies the gateway ID.
  vgw_routetable.id
    string    Specifies the route ID.
  vgw_routetable.nexthop
    string    Specifies the next hop ID.
  vgw_routetable.obtain_mode
    string    Specifies the route type.
    
    - **customized**: default route
    - **specific**: custom route
    - **bgp**: BGP route
  vgw_routetable.status
    string    Specifies the route status.
    
    - **ACTIVE**: The route has been delivered.
    - **ERROR**: Failed to deliver the route.
    - **PENDING_CREATE**: The route is to be delivered.
  vgw_routetable.tenant_id
    string    Specifies the tenant ID.
  vgw_routetable.type
    string    Specifies the next hop type.
    - vif_peer: virtual interface peer
    - gdgw: global DC gateway
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vgw_routetable": [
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
