# UpdateVgwCertificate

This API is used to update certificate information of a tenant's VPN gateway, including the signature certificate, signature private key, encryption certificate, encryption private key, and CA certificate chain. Currently, only SM certificates are supported.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/vpn-gateways/{{vgw_id}}/certificate/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Specifies the certificate ID of a VPN gateway.
  --vgw_id
    required    string    path    Specifies a VPN gateway instance ID.
  --certificate
    required    string    body    Specifies the certificate.
  --certificate.certificate
    optional    string    body    Specifies the certificate content
  --certificate.certificate_chain
    optional    string    body    Specifies the VPN gateway's CA certificate content.
  --certificate.enc_certificate
    optional    string    body    Specifies the content of an SM encryption certificate.
  --certificate.enc_private_key
    optional    string    body    Specifies the private key of an SM encryption certificate.
  --certificate.name
    optional    string    body    Specifies the VPN gateway's certificate name.
  --certificate.private_key
    optional    string    body    Specifies the certificate private key
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN UpdateVgwCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateVgwCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certificate": {
      "certificate": "string",
      "certificate_chain": "string",
      "enc_certificate": "string",
      "enc_private_key": "string",
      "name": "string",
      "private_key": "string"
    }
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value",
    "vgw_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN UpdateVgwCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificate
    string    Specifies the certificate.
  certificate.id
    string    Specifies the certificate ID of the VPN gateway.
  certificate.name
    string    Specifies the certificate name of the VPN gateway.
  certificate.vgw_id
    string    Specifies a VPN gateway ID.
  certificate.issuer
    string    Specifies the certificate issue
  certificate.signature_algorithm
    string    Specifies the certificate signature algorithm
  certificate.certificate_serial_number
    string    Specifies the certificate serial number
  certificate.certificate_subject
    string    Specifies the certificate subject
  certificate.certificate_expire_time
    string    Specifies the certificate expiration time
  certificate.certificate_chain_serial_number
    string    Specifies the serial number of the CA certificate.
  certificate.certificate_chain_subject
    string    Specifies the CA certificate subject.
  certificate.certificate_chain_expire_time
    string    Specifies the time when the CA certificate expires.
  certificate.enc_certificate_serial_number
    string    Specifies the serial number of an SM encryption certificate.
  certificate.enc_certificate_subject
    string    Specifies the subject of an SM encryption certificate.
  certificate.enc_certificate_expire_time
    string    Specifies the time when an SM encryption certificate expires.
  certificate.created_at
    string    Specifies the creation time.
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
    "signature_algorithm": "string",
    "vgw_id": "string"
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
