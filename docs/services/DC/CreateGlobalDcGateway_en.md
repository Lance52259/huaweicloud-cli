# CreateGlobalDcGateway

This API is used to create a global DC gateway that can be attached to an enterprise router.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/global-dc-gateways`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --global_dc_gateway.name
    required    string    body    Specifies the name of the global DC gateway.
  --global_dc_gateway.address_family
    optional    string    body    Specifies the IP address family of the global DC gateway.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: Both IPv4 and IPv6 are supported.
  --global_dc_gateway.bgp_asn
    optional    integer    body    Specifies the ASN assigned to the global DC gateway.
  --global_dc_gateway.description
    optional    string    body    Provides supplementary information about the global DC gateway.
  --global_dc_gateway.enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project that the global DC gateway belongs to.
  --global_dc_gateway.tags.[N].key
    optional    string    body    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --global_dc_gateway.tags.[N].value
    optional    string    body    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  --global_dc_gateway.tenant_id
    optional    string    body    Specifies the tenant ID.
```

## Examples

1. Run `hcloud DC CreateGlobalDcGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateGlobalDcGateway --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "global_dc_gateway": {
      "address_family": "value",
      "bgp_asn": 1,
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tenant_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DC CreateGlobalDcGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  global_dc_gateway
    string    -
  global_dc_gateway.address_family
    string    Specifies the IP address family of the global DC gateway.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: Both IPv4 and IPv6 are supported.
  global_dc_gateway.admin_state_up
    boolean    Specifies the administrative status of the global DC gateway.
    
    - **true**: The global DC gateway is available.
    - **false**: The global DC gateway is frozen.
  global_dc_gateway.available_peer_link_count
    integer    Specifies the number of peer links that can be created for a global DC gateway.
  global_dc_gateway.bgp_asn
    integer    Specifies the BGP ASN of the global DC gateway.
  global_dc_gateway.created_time
    string    Specifies the time when the global DC gateway was created.
  global_dc_gateway.current_peer_link_count
    integer    Specifies the number of peer links allowed on a global DC gateway, indicating the number of enterprise routers that the global DC gateway can be attached to.
  global_dc_gateway.description
    string    Provides supplementary information about the global DC gateway.
  global_dc_gateway.enterprise_project_id
    string    Specifies the ID of the enterprise project that the global DC gateway belongs to.
  global_dc_gateway.global_center_network_id
    string    Specifies the ID of the central network that the global DC gateway is added to.
  global_dc_gateway.id
    string    Specifies the global DC gateway ID.
  global_dc_gateway.location_name
    string    Specifies the location of the global DC gateway.
  global_dc_gateway.name
    string    Specifies the name of the global DC gateway.
  global_dc_gateway.region_id
    string    Specifies the region of the global DC gateway.
  global_dc_gateway.status
    string    -
  global_dc_gateway.tags
    array    Specifies the tag added to the global DC gateway.
  global_dc_gateway.tags.key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  global_dc_gateway.tags.value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  global_dc_gateway.tenant_id
    string    Specifies the project ID.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "global_dc_gateway": {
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
    "location_name": "Beijing-Zhongjin",
    "name": "global-dc-gateway-name",
    "region_id": "cn-north4",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "tenant_id": "cef6293371db41929ffd7459d5fd6e01"
  },
  "request_id": "ab25f4f5-46a6-4f2b-aaef-7510f0f06da2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
