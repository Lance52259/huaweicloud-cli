# UpdateVpnServer

This API is used to update a specified VPN server.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --vpn_server.client_auth_type
    optional    string    body    Specifies the client authentication mode.
  --vpn_server.client_cidr
    optional    string    body    Specifies a client CIDR block.
  --vpn_server.dns_servers.[N]
    optional    array<string>    body    Specifies the DNS servers.
  --vpn_server.idp_name
    optional    string    body    Identity Provider Name.
  --vpn_server.local_subnets.[N]
    optional    array<string>    body    Specifies a local CIDR block list. At least one local CIDR block must be specified.
  --vpn_server.server_certificate.id
    optional    string    body    Specifies a certificate ID, which is certificate_id in CCM.
  --vpn_server.ssl_options.encryption_algorithm
    optional    string    body    Specifies an encryption algorithm.
  --vpn_server.ssl_options.port
    optional    integer    body    Specifies a port.
  --vpn_server.ssl_options.protocol
    optional    string    body    Specifies a protocol.
```

## Examples

1. Run `hcloud VPN UpdateVpnServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateVpnServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "vpn_server": {
      "client_auth_type": "value",
      "client_cidr": "value",
      "dns_servers": [
        {}
      ],
      "idp_name": "value",
      "local_subnets": [
        {}
      ],
      "server_certificate": {
        "id": "value"
      },
      "ssl_options": {
        "encryption_algorithm": "value",
        "port": 1,
        "protocol": "value"
      }
    }
  },
  "path": {
    "project_id": "value",
    "vpn_server_id": "value"
  }
}
```

```bash
hcloud VPN UpdateVpnServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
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
