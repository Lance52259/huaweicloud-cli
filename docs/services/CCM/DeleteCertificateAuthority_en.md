# DeleteCertificateAuthority

This API is used to delete a CA as scheduled. The scheduled time range can be 7 to 30 days. 
> Only the CAs in the **Pending activation** or **Disabled** status can be deleted. If the CA certificate is in the **Pending activation** status, the CA certificate will be deleted immediately. Scheduled deletion is not supported.

- Service: CCM (CCM)
- API Version: v1
- Request: `DELETE /v1/private-certificate-authorities/{{ca_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ca_id
    required    string    path    ID of the CA certificate you plan to delete.
  --pending_days
    required    string    query    Delayed deletion time, in days
```

## Examples

```bash
hcloud CCM DeleteCertificateAuthority --cli-profile=profileName --ca_id=value --pending_days=value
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
