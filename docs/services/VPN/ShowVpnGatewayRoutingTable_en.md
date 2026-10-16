# ShowVpnGatewayRoutingTable

Querying the routing table of a VPN gateway

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/routing-table`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vgw_id
    required    string    path    Specifies a VPN gateway instance ID.
  --is_include_nexthop_resource
    optional    boolean    query    is nexthop resource included in the response or not
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
  --offset
    optional    integer    query    Specifies the offset for pagination query.
```

## Examples

1. Run `hcloud VPN ShowVpnGatewayRoutingTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ShowVpnGatewayRoutingTable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "vgw_id": "value"
  },
  "query": {
    "is_include_nexthop_resource": true,
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

```bash
hcloud VPN ShowVpnGatewayRoutingTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  routing_table
    array    Specifies the routing table.
  routing_table.as_path
    string    BGP route AS path
  routing_table.destination
    string    destination subnet
  routing_table.med
    integer    BGP route med value
  routing_table.nexthop
    string    nexthop IP address
  routing_table.nexthop_resource
    string    -
  routing_table.nexthop_resource.id
    string    nexthop resource id
  routing_table.nexthop_resource.type
    string    nexthop resource type
  routing_table.origin
    string    BGP route origin
  routing_table.outbound_interface_ip
    string    outbound interface IP address
  total_count
    integer    Specifies the routing total count of gateway
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "routing_table": [
    {
      "as_path": "string",
      "destination": "string",
      "med": 0,
      "nexthop": "string",
      "nexthop_resource": {
        "id": "string",
        "type": "vpn_connection"
      },
      "origin": "string",
      "outbound_interface_ip": "string"
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
