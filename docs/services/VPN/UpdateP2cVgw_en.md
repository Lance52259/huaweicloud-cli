# UpdateP2cVgw

This API is used to update a P2C VPN gateway with a specified ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --p2c_vgw_id
    required    string    path    Specifies the ID of a P2C VPN gateway instance.
  --p2c_vpn_gateway.eip_id
    optional    string    body    Specifies an EIP ID. This EIP will be bound to a P2C VPN gateway. Before binding a new EIP, you need to unbind the current EIP.
  --p2c_vpn_gateway.name
    optional    string    body    Specifies the name of a P2C VPN gateway. The value is a string of 1 to 64 characters, including letters, digits, and underscores (_).
```

## Examples

```bash
hcloud VPN UpdateP2cVgw --cli-profile=profileName --project_id=value --p2c_vgw_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  p2c_vpn_gateway
    string    Specifies the p2c vpn gateway.
  p2c_vpn_gateway.id
    string    Specifies the ID of a P2C VPN gateway.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "p2c_vpn_gateway": {
    "id": "string"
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
