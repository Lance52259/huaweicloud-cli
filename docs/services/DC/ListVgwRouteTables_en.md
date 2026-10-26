# ListVgwRouteTables

CAUTION：Existing Virtual Gateway relate by ER is not support querying route tables.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/vgw/{{vgw_id}}/routetables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vgw_id
    required    string    path    vgw_id
  --address_family.[N]
    optional    array<string>    query    query by address_family
  --destination.[N]
    optional    array<string>    query    query by destination
  --nexthop.[N]
    optional    array<string>    query    query by nexthop
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListVgwRouteTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListVgwRouteTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  },
  "query": {
    "address_family.[N]": [
      "value1"
    ],
    "destination.[N]": [
      "value1"
    ],
    "nexthop.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListVgwRouteTables --cli-profile=profileName --cli-jsonInput=request.json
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
