# UpdateApplicationInstanceActiveCertificate

This API is used to activate application instance certificates to implement certificate rotation. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/certificates/{{certificate_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --certificate_id
    required    string    path    Certificate ID.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter UpdateApplicationInstanceActiveCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateApplicationInstanceActiveCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_instance_id": "value",
    "certificate_id": "value",
    "instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter UpdateApplicationInstanceActiveCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_instance_certificate
    string    Application certificate.
  application_instance_certificate.algorithm
    string    Certificate generation algorithm.
  application_instance_certificate.certificate
    string    Application certificate.
  application_instance_certificate.certificate_id
    string    Application certificate ID.
  application_instance_certificate.expiry_date
    integer    Certificate expiration time.
  application_instance_certificate.status
    string    Certificate status.
  application_instance_certificate.key_size
    string    Key size.
  application_instance_certificate.issue_date
    integer    Certificate generation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_instance_certificate": {
    "algorithm": "SHA256withRSA",
    "certificate": "certificate text",
    "certificate_id": "cer-5c81c5ce-c16c-4a5d-8e55-f491f2239f1a",
    "expiry_date": 1767916800000,
    "issue_date": 1752048619976,
    "key_size": "3072",
    "status": "ACTIVE"
  }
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
