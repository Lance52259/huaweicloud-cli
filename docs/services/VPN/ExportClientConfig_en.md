# ExportClientConfig

This API is used to export client configuration information.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/client-config/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --os_type
    optional    string    body    Indicates the operating system type.
```

## Examples

```bash
hcloud VPN ExportClientConfig --cli-profile=profileName --project_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  client_config
    string    Indicates the client configuration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "client_config": "client dev tun proto tcp remote xx.xx.xx.xx 1194 resolv-retry infinite nobind remote-cert-tls server data-ciphers AES-128-GCM --cert {user.crt} --key {user.key} verb 3 \u003cca\u003e -----BEGIN CERTIFICATE----- XXXXXXXXXXXXXXXXXXXXXX -----END CERTIFICATE----- \u003c/ca\u003e\nreneg-sec 0 "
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
