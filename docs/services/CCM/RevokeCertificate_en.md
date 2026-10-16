# RevokeCertificate

This API is used to revoke a certificate. 
> Note: If you do not want to provide the revocation reason, set the request body to **{}**. Otherwise, an error will be reported.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificates/{{certificate_id}}/revoke`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    ID of the private certificate you want to revoke.
  --reason
    optional    string    body    Reason for revocation. The options are as follows: 
      - **UNSPECIFIED**: No revocation reason is specified during revocation. The default value is used.
     - **KEY_COMPROMISE**: The certificate key material is disclosed.
     - **CERTIFICATE_AUTHORITY_COMPROMISE**: CA key materials may be disclosed on the issuing path.
     - **AFFILIATION_CHANGED**: The subject or other information in the certificate has been changed.
     - **SUPERSEDED**: This certificate has been replaced.
     - **CESSATION_OF_OPERATION**: The entity in this certificate or issuing path has ceased to operate
     - **CERTIFICATE_HOLD**: The certificate is invalid at present and may take effect in the future.
     - **PRIVILEGE_WITHDRAWN**: The certificate no longer has the permission on the attributes it declares.
     - **ATTRIBUTE_AUTHORITY_COMPROMISE**: The certificate authority that warrants this certificate attribute may have been compromised. 
    > Note: If you do not want to provide the revocation reason, set the request body to "{}". Otherwise, an error will be reported. **UNSPECIFIED** is the default value.
```

## Examples

```bash
hcloud CCM RevokeCertificate --cli-profile=profileName --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
