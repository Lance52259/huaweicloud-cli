# ImportExternalIdPCertificate

This API is used to import external identity provider certificates. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/external-idp/{{idp_id}}/certificate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --idp_id
    required    string    path    Globally unique ID of an external identity provider.
  --certificate_use
    required    string    body    Usage of an identity provider certificate. Currently, only signature is supported.
  --x509_certificate_in_pem
    required    string    body    Identity provider certificate content in the PEM format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore ImportExternalIdPCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore ImportExternalIdPCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certificate_use": "SIGNING",
    "x509_certificate_in_pem": "string"
  },
  "path": {
    "identity_store_id": "value",
    "idp_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore ImportExternalIdPCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificate_id
    string    Globally unique ID of a certificate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_id": "cef00a42-28a6-4218-a137-xxxxxxxx"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
