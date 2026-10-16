# UpdateVpnConnectionsLogConfig

Modifying VPN connection log config

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}/log-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --p2c_vgw_id
    required    string    path    Specifies the ID of a P2C VPN gateway instance.
  --log_config.log_group_id
    required    string    body    Specifies the log group id.
  --log_config.log_stream_id
    required    string    body    Specifies the log stream id.
```

## Examples

```bash
hcloud VPN UpdateVpnConnectionsLogConfig --cli-profile=profileName --project_id=value --p2c_vgw_id=value --log_config.log_group_id=value --log_config.log_stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  log_config
    string    Specifies the log config.
  log_config.log_group_id
    string    Specifies the log group id.
  log_config.log_stream_id
    string    Specifies the log stream id.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_config": {
    "log_group_id": "string",
    "log_stream_id": "string"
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
