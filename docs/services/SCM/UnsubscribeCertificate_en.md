# UnsubscribeCertificate

This API is used to unsubscribe from a certificate.

- Service: SCM (SCM)
- API Version: v3
- Request: `DELETE /v3/scm/certificates/{{cert_id}}/unsubscribe`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cert_id
    required    string    path    Certificate ID.
```

## Examples

```bash
hcloud SCM UnsubscribeCertificate --cli-profile=profileName --cert_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  unsubscribe_results
    string    Unsubscription result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "unsubscribe_results": "SUCCESS"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
