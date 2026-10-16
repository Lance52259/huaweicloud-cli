# ShowVpnGatewayCertificate

This API is used to query certificates of a VPN gateway with a specified gateway ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/certificate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vgw_id
    required    string    path    Specifies a VPN gateway instance ID.
```

## Examples

```bash
hcloud VPN ShowVpnGatewayCertificate --cli-profile=profileName --project_id=value --vgw_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  certificate
    string    Specifies the certificate.
  certificate.certificate_chain_expire_time
    string    Specifies the time when the CA certificate expires.
  certificate.certificate_chain_serial_number
    string    Specifies the serial number of the CA certificate.
  certificate.certificate_chain_subject
    string    Specifies the CA certificate subject.
  certificate.certificate_expire_time
    string    Specifies the certificate expiration time
  certificate.certificate_serial_number
    string    Specifies the certificate serial number
  certificate.certificate_subject
    string    Specifies the certificate subject
  certificate.created_at
    string    Specifies the creation time.
  certificate.enc_certificate_expire_time
    string    Specifies the time when an SM encryption certificate expires.
  certificate.enc_certificate_serial_number
    string    Specifies the serial number of an SM encryption certificate.
  certificate.enc_certificate_subject
    string    Specifies the subject of an SM encryption certificate.
  certificate.id
    string    Specifies the certificate ID of the VPN gateway.
  certificate.issuer
    string    Specifies the certificate issue
  certificate.name
    string    Specifies the certificate name of the VPN gateway.
  certificate.project_id
    string    Specifies the tenant's project ID.
  certificate.signature_algorithm
    string    Specifies the certificate signature algorithm
  certificate.status
    string    Specifies the gateway certificate status.
  certificate.updated_at
    string    Specifies the update time.
  certificate.vgw_id
    string    Specifies a VPN gateway ID.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate": {
    "certificate_chain_expire_time": "string",
    "certificate_chain_serial_number": "string",
    "certificate_chain_subject": "string",
    "certificate_expire_time": "string",
    "certificate_serial_number": "string",
    "certificate_subject": "string",
    "created_at": "string",
    "enc_certificate_expire_time": "string",
    "enc_certificate_serial_number": "string",
    "enc_certificate_subject": "string",
    "id": "string",
    "issuer": "string",
    "name": "string",
    "project_id": "string",
    "signature_algorithm": "string",
    "status": "BOUND",
    "updated_at": "string",
    "vgw_id": "string"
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
