# BatchPushCertificate

This API is used to push an SSL certificate to another Huawei Cloud service in batches, such as Elastic Load Balance (ELB), Web Application Firewall (WAF), and Content Delivery Network (CDN).

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/{{certificate_id}}/batch-push`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
  --target_projects.[N]
    required    array<string>    body    Region where the service you want to push a certificate to is deployed, for example, CDN, ELB, or WAF.
  --target_service
    required    string    body    Service to which the certificate is pushed. Currently, certificates can only be pushed to CDN, WAF, and ELB.
```

## Examples

1. Run `hcloud SCM BatchPushCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM BatchPushCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "target_projects": [
      {}
    ],
    "target_service": "value"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

```bash
hcloud SCM BatchPushCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].project_name
    string    Region name, for example, cn-north-7.
  results.[N].cert_id
    string    Certificate ID.
  results.[N].message
    string    Push result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "cert_id": "scs16751254852691",
      "message": "success",
      "project_name": "cn-north-7"
    }
  ]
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
