# CheckClientCaCertificate

This API is used to check validity of the client CA when you create a server.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/client-ca-certificates/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --client_ca_certificate.content
    required    string    body    Specifies the content.
  --client_ca_certificate.name
    optional    string    body    Specifies a certificate name.
```

## Examples

```bash
hcloud VPN CheckClientCaCertificate --cli-profile=profileName --project_id=value --client_ca_certificate.content=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  expiration_time
    string    Specifies the expiration time.
  issuer
    string    Specifies an issuer.
  name
    string    Specifies a certificate name.
  serial_number
    string    Specifies a serial number.
  signature_algorithm
    string    Specifies the signature algorithm of the client CA certificate.
  subject
    string    Specifies the body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "expiration_time": "2023-02-08T02:39:50.032Z",
  "issuer": "xxxxx",
  "name": "client_ca_8sux3d",
  "serial_number": "5316xxxxxxxxxxxxx6819",
  "signature_algorithm": "SHA256",
  "subject": "C = CN, O = Huawei, CN = XXX"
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
