# UpdateConnectGateway

This API is used to update a connect gateway.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connect_gateway_id
    required    string    path    Specifies the connect gateway ID.
  --connect_gateway.address_family
    optional    string    body    Specifies the address family.
  --connect_gateway.description
    optional    string    body    Provides supplementary information about the connect gateway.
  --connect_gateway.name
    optional    string    body    Specifies the gateway name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC UpdateConnectGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateConnectGateway --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connect_gateway": {
      "address_family": "value",
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC UpdateConnectGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connect_gateway
    string    -
  connect_gateway.access_site
    string    Specifies the access site of the connect gateway.
  connect_gateway.address_family
    string    Specifies the address family.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: IPv4 and IPv6 are supported.
  connect_gateway.bgp_asn
    integer    Specifies the BGP ASN.
  connect_gateway.created_time
    string    Specifies the time when the connect gateway was created.
  connect_gateway.current_geip_count
    integer    Specifies the number of global EIPs bound to the connect gateway.
  connect_gateway.description
    string    Provides supplementary information about the connect gateway.
  connect_gateway.gateway_site
    string    Specifies the gateway location.
  connect_gateway.gcb_id
    string    Specifies the global connection bandwidth ID.
  connect_gateway.id
    string    Specifies the unique ID of the connect gateway.
  connect_gateway.name
    string    Specifies the gateway name.
  connect_gateway.status
    string    Specifies the connect gateway status.
    
    - **DOWN**: The connect gateway is not in use or the associated device goes down.
    - **ACTIVE**: The connect gateway is normal.
    - **ERROR**: The connect gateway is abnormal.
  connect_gateway.tenant_id
    string    Specifies the tenant ID.
  connect_gateway.updated_time
    string    Specifies the time when the connect gateway was updated.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connect_gateway": {
    "access_site": "string",
    "address_family": "ipv4",
    "bgp_asn": 0,
    "created_time": "string",
    "current_geip_count": 0,
    "description": "string",
    "gateway_site": "string",
    "gcb_id": "string",
    "id": "string",
    "name": "string",
    "status": "string",
    "tenant_id": "string",
    "updated_time": "string"
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
