# ListP2cVgwConnections

List p2c vpn gateway connections

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --p2c_vgw_id
    required    string    path    Specifies the ID of a P2C VPN gateway instance.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --offset
    optional    integer    query    Specifies the offset for pagination query.
```

## Examples

```bash
hcloud VPN ListP2cVgwConnections --cli-profile=profileName --project_id=value --p2c_vgw_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connections
    array    Specifies the connections.
  connections.client_ip
    string    Specifies the IP address of a client.
  connections.client_user_name
    string    Specifies the username of a client.
  connections.client_virtual_ip
    string    Specifies the virtual IP address of a client.
  connections.connection_established_time
    string    Specifies the time when a connection is established.
  connections.connection_id
    string    Specifies a connection ID.
  connections.inbound_bytes
    integer    Specifies the number of inbound bytes.
  connections.inbound_packets
    integer    Specifies the number of inbound packets.
  connections.outbound_bytes
    integer    Specifies the number of outbound bytes.
  connections.outbound_packets
    integer    Specifies the number of outbound packets.
  connections.timestamp
    string    Specifies the timestamp.
  request_id
    string    Specifies a request ID.
  total_count
    integer    Indicates the total number of resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "client_ip": "string",
      "client_user_name": "string",
      "client_virtual_ip": "string",
      "connection_established_time": "string",
      "connection_id": "string",
      "inbound_bytes": 0,
      "inbound_packets": 0,
      "outbound_bytes": 0,
      "outbound_packets": 0,
      "timestamp": "string"
    }
  ],
  "request_id": "string",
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
