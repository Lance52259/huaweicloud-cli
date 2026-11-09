# BatchPushCertificate

This API is used to push an SSL certificate to another Huawei Cloud service in batches, such as Elastic Load Balance (ELB), Web Application Firewall (WAF), and Content Delivery Network (CDN).

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/{{certificate_id}}/batch-push`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
  --target_projects.[N]
    required    array<string>    body    Region where the service you want to push a certificate to is deployed, for example, CDN, ELB, or WAF.
  --target_service
    required    string    body    Service to which the certificate is pushed. Currently, certificates can only be pushed to CDN, WAF, and ELB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM BatchPushCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM BatchPushCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "target_projects": [
      {}
    ],
    "target_service": "string"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM BatchPushCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
