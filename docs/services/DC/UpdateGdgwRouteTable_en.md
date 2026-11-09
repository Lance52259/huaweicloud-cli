# UpdateGdgwRouteTable

This API is used to modify the route tables for a global DC gateway.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/gdgw/{{gdgw_id}}/routetables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --gdgw_id
    required    string    path    Specifies the global DC gateway ID.
  --dry_run
    optional    boolean    body    Specifies whether dry run is allowed.
  --gdgw_routetable.add_routes.[N]
    optional    array<string>    body    Specifies the routes to be added.
  --gdgw_routetable.del_routes.[N]
    optional    array<string>    body    Specifies the routes to be deleted.
  --gdgw_routetable.update_routes.[N]
    optional    array<string>    body    Specifies the routes to be updated. Only the additional information about the routes can be updated. The routes will not be updated for the switch.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC UpdateGdgwRouteTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateGdgwRouteTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "gdgw_routetable": {
      "add_routes": [
        {}
      ],
      "del_routes": [
        {}
      ],
      "update_routes": [
        {}
      ]
    }
  },
  "path": {
    "gdgw_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC UpdateGdgwRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  gdgw_routetable.[N].id
    string    Specifies the route ID.
  gdgw_routetable.[N].tenant_id
    string    Specifies the tenant ID.
  gdgw_routetable.[N].gateway_id
    string    Specifies the gateway ID.
  gdgw_routetable.[N].destination
    string    Specifies the subnet the route is destined for.
  gdgw_routetable.[N].nexthop
    string    Specifies the next hop ID.
  gdgw_routetable.[N].obtain_mode
    string    Specifies the route type.
    
    - **customized**: default route
    - **specific**: custom route
    - **bgp**: BGP route
  gdgw_routetable.[N].status
    string    Specifies the route status.
    
    - **ACTIVE**: The route has been delivered.
    - **ERROR**: Failed to deliver the route.
    - **PENDING_CREATE**: The route is to be delivered.
  gdgw_routetable.[N].address_family
    string    Specifies the address family.
    
    - **ipv4**: IPv4 addresses
    - **ipv6**: IPv6 addresses
  gdgw_routetable.[N].description
    string    Describes the route.
  gdgw_routetable.[N].type
    string    Specifies the next hop type.
    - vif_peer: virtual interface peer
    - gdgw: global DC gateway
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gdgw_routetable": [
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
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
