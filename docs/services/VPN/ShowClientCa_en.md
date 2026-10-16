# ShowClientCa

This API is used to query a client CA certificate.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/client-ca-certificates/{{client_ca_certificate_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --client_ca_certificate_id
    required    string    path    Specifies the ID of a client CA certificate.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
```

## Examples

```bash
hcloud VPN ShowClientCa --cli-profile=profileName --project_id=value --client_ca_certificate_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  client_ca_certificate
    string    Specifies the client ca certificate.
  client_ca_certificate.created_at
    string    Specifies the creation time.
  client_ca_certificate.expiration_time
    string    Specifies the expiration time.
  client_ca_certificate.id
    string    ID
  client_ca_certificate.issuer
    string    Specifies an issuer.
  client_ca_certificate.name
    string    Specifies a certificate name.
  client_ca_certificate.serial_number
    string    Specifies a serial number.
  client_ca_certificate.signature_algorithm
    string    Specifies the signature algorithm of the client CA certificate.
  client_ca_certificate.subject
    string    Specifies the body.
  client_ca_certificate.updated_at
    string    Specifies the update time.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "client_ca_certificate": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "expiration_time": "2023-02-08T02:39:50.032Z",
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "issuer": "xxxxx",
    "name": "client_ca_8sux3d",
    "serial_number": "5316xxxxxxxxxxxxx6819",
    "signature_algorithm": "SHA256",
    "subject": "C = CN, O = Huawei, CN = XXX",
    "updated_at": "2023-02-08T02:39:50.032Z"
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
