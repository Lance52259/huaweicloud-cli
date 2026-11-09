# UpdateVpnConnectionsLogConfig

Modifying VPN connection log config

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}/log-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --p2c_vgw_id
    required    string    path    Specifies the ID of a P2C VPN gateway instance.
  --log_config
    required    string    body    Specifies the log config.
  --log_config.log_group_id
    required    string    body    Specifies the log group id.
  --log_config.log_stream_id
    required    string    body    Specifies the log stream id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN UpdateVpnConnectionsLogConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateVpnConnectionsLogConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_config": {
      "log_group_id": "string",
      "log_stream_id": "string"
    }
  },
  "path": {
    "p2c_vgw_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN UpdateVpnConnectionsLogConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
