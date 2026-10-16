# ShowConnectionMonitor

This API used to query a VPN connection monitor with a specified ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/connection-monitors/{{connection_monitor_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_monitor_id
    required    string    path    Specifies the ID of a VPN connection monitor.
```

## Examples

```bash
hcloud VPN ShowConnectionMonitor --cli-profile=profileName --project_id=value --connection_monitor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connection_monitor
    string    the monitor of vpn connection
  connection_monitor.destination_ip
    string    Specifies the destination address to be monitored.
  connection_monitor.id
    string    Specifies the ID of a VPN connection monitor.
  connection_monitor.proto_type
    string    Specifies the protocol used by NQA. It is a reserved field. Currently, the default value **icmp** is used.
  connection_monitor.source_ip
    string    Specifies the source address to be monitored.
  connection_monitor.status
    string    Specifies the status of a VPN connection monitor.
  connection_monitor.type
    string    Specifies the type of objects to be monitored. The value can only be **gateway**.
  connection_monitor.vpn_connection_id
    string    Specifies the ID of the VPN connection to be monitored.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_monitor": {
    "destination_ip": "string",
    "id": "string",
    "proto_type": "string",
    "source_ip": "string",
    "status": "string",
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
