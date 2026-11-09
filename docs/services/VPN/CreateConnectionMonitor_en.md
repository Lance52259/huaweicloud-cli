# CreateConnectionMonitor

This API is used to create a VPN connection monitor.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/connection-monitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_monitor
    required    string    body    Specifies the monitor of vpn connection
  --connection_monitor.vpn_connection_id
    required    string    body    Specifies the ID of the VPN connection to be monitored.
```

## Examples

```bash
hcloud VPN CreateConnectionMonitor --cli-profile=profileName --project_id=value --connection_monitor=value --connection_monitor.vpn_connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  connection_monitor
    string    Specifies the monitor of vpn connection.
  connection_monitor.id
    string    Specifies the ID of a VPN connection monitor.
  connection_monitor.vpn_connection_id
    string    Specifies the ID of the VPN connection to be monitored.
  connection_monitor.type
    string    Specifies the type of objects to be monitored. The value can only be **gateway**.
  connection_monitor.source_ip
    string    Specifies the source address to be monitored.
  connection_monitor.destination_ip
    string    Specifies the destination address to be monitored.
  connection_monitor.proto_type
    string    Specifies the protocol used by NQA. It is a reserved field. Currently, the default value **icmp** is used.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "connection_monitor": {
    "destination_ip": "string",
    "id": "string",
    "proto_type": "string",
    "source_ip": "string",
    "type": "string",
    "vpn_connection_id": "string"
  },
  "request_id": "string"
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
