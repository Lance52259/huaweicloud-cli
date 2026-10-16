# ListVpnGatewayCertificates

This API is used to query the vpn gateway certificate list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-gateway-certificates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
  --pre_expire_days
    optional    integer    query    Certificate pre-expire days
```

## Examples

```bash
hcloud VPN ListVpnGatewayCertificates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies a request ID.
  vpn_gateway_certificates
    array    Vpn Gateway certificates
  vpn_gateway_certificates.certificate_chain_expire_time
    string    Specifies the time when the CA certificate expires.
  vpn_gateway_certificates.certificate_chain_serial_number
    string    Specifies the serial number of the CA certificate.
  vpn_gateway_certificates.certificate_chain_subject
    string    Specifies the CA certificate subject.
  vpn_gateway_certificates.certificate_expire_time
    string    Specifies the certificate expiration time
  vpn_gateway_certificates.certificate_serial_number
    string    Specifies the certificate serial number
  vpn_gateway_certificates.certificate_subject
    string    Specifies the certificate subject
  vpn_gateway_certificates.created_at
    string    Specifies the creation time.
  vpn_gateway_certificates.enc_certificate_expire_time
    string    Specifies the time when an SM encryption certificate expires.
  vpn_gateway_certificates.enc_certificate_serial_number
    string    Specifies the serial number of an SM encryption certificate.
  vpn_gateway_certificates.enc_certificate_subject
    string    Specifies the subject of an SM encryption certificate.
  vpn_gateway_certificates.id
    string    Specifies the certificate ID of the VPN gateway.
  vpn_gateway_certificates.issuer
    string    Specifies the certificate issue
  vpn_gateway_certificates.name
    string    Specifies the certificate name of the VPN gateway.
  vpn_gateway_certificates.project_id
    string    Specifies the tenant's project ID.
  vpn_gateway_certificates.signature_algorithm
    string    Specifies the certificate signature algorithm
  vpn_gateway_certificates.status
    string    Specifies the gateway certificate status.
  vpn_gateway_certificates.updated_at
    string    Specifies the update time.
  vpn_gateway_certificates.vgw_id
    string    Specifies a VPN gateway ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vpn_gateway_certificates": [
    {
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
    }
  ]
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
