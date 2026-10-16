# PushCertificate

This API is used to push an SSL certificate to another HUAWEI CLOUD service, such as Elastic Load Balance (ELB), Web Application Firewall (WAF), and Content Delivery Network (CDN).

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/{{certificate_id}}/push`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
  --target_project
    required    string    body    Region where the service you want to push a certificate to is deployed.
  --target_service
    required    string    body    Service to which the certificate is pushed. Currently, certificates can only be pushed to CDN, WAF, and ELB.
```

## Examples

```bash
hcloud SCM PushCertificate --cli-profile=profileName --certificate_id=value --target_project=value --target_service=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
