# UpdateGlobalDcGateway

This API is used to update a global DC gateway, for example, the name and description of a global DC gateway.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --global_dc_gateway_id
    required    string    path    Specifies the global DC gateway ID.
  --global_dc_gateway.address_family
    optional    string    body    Specifies the IP address family of the global DC gateway.
  --global_dc_gateway.description
    optional    string    body    Provides supplementary information about the global DC gateway.
  --global_dc_gateway.name
    optional    string    body    Specifies the name of the global DC gateway.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC UpdateGlobalDcGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateGlobalDcGateway --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "global_dc_gateway": {
      "address_family": "dual",
      "description": "global-dc-gateway-description",
      "name": "global-dc-gateway-name"
    }
  },
  "path": {
    "global_dc_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC UpdateGlobalDcGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  global_dc_gateway.id
    string    Specifies the global DC gateway ID.
  global_dc_gateway.tenant_id
    string    Specifies the project ID.
  global_dc_gateway.name
    string    Specifies the name of the global DC gateway.
  global_dc_gateway.description
    string    Provides supplementary information about the global DC gateway.
  global_dc_gateway.reason
    string    Specifies the cause of the failure to create the global DC gateway.
  global_dc_gateway.enterprise_project_id
    string    Specifies the ID of the enterprise project that the global DC gateway belongs to.
  global_dc_gateway.global_center_network_id
    string    Specifies the ID of the central network that the global DC gateway is added to.
  global_dc_gateway.bgp_asn
    integer    Specifies the BGP ASN of the global DC gateway.
  global_dc_gateway.region_id
    string    Specifies the region of the global DC gateway.
  global_dc_gateway.location_name
    string    Specifies the location where the underlying device of the global DC gateway is deployed.
  global_dc_gateway.locales.en_us
    string    Specifies the region name in English.
  global_dc_gateway.locales.zh_cn
    string    Specifies the region name in Chinese.
  global_dc_gateway.current_peer_link_count
    integer    Specifies the number of peer links allowed on a global DC gateway, indicating the number of enterprise routers that the global DC gateway can be attached to.
  global_dc_gateway.available_peer_link_count
    integer    Specifies the number of peer links that can be created for a global DC gateway.
  global_dc_gateway.tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  global_dc_gateway.tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  global_dc_gateway.admin_state_up
    boolean    Specifies the administrative status of the global DC gateway.
    
    - **true**: The global DC gateway is available.
    - **false**: The global DC gateway is frozen.
  global_dc_gateway.status
    string    Specifies the status of the global DC gateway.- **DOWN**: The global DC gateway is faulty.- **PENDING_UPDATE**: The global DC gateway is being updated.- **ACTIVE**: The global DC gateway is available.- **ERROR**: An error occurred.
  global_dc_gateway.created_time
    string    Specifies the time when the global DC gateway was created.
  global_dc_gateway.updated_time
    string    Specifies the time when the global DC gateway was updated.
  global_dc_gateway.address_family
    string    Specifies the IP address family of the global DC gateway.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: Both IPv4 and IPv6 are supported.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "global_dc_gateway": "string",
  "request_id": "55ed3599-d48a-4573-b6e7-0af2817dd229"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
