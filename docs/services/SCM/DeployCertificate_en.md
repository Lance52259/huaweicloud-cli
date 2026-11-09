# DeployCertificate

This API is used to deploy an SSL certificate to another Huawei Cloud service, such as Elastic Load Balance (ELB), Web Application Firewall (WAF), and Content Delivery Network (CDN).

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/{{certificate_id}}/deploy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --certificate_id
    required    string    path    Certificate ID.
  --service_name
    required    string    body    Service to which the certificate is pushed. Currently, certificates can only be pushed to CDN, WAF, and ELB.
  --project_name
    optional    string    body    Name of the project where the resource to be deployed is located. If the resource is deployed in the main project, the value is the region ID.
  --resources.[N].domain_name
    optional    string    body    Domain name to be deployed. Currently, this parameter is required only when CDN is deployed, that is, the domain name to be accelerated. The domain name must match the certificate.
  --resources.[N].enterprise_project_id
    optional    string    body    ID of the enterprise project to which the resource to be deployed belongs. This parameter is mandatory only when WAF resources are deployed.
  --resources.[N].id
    optional    string    body    Resource ID. This parameter is mandatory when WAF or ELB is deployed.
  --resources.[N].type
    optional    string    body    Resource type. Currently, this parameter is required only when WAF resources are deployed. The value can be **cloud** for cloud mode or **premium** for dedicated mode.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM DeployCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM DeployCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "project_name": "string",
    "resources": [
      {
        "domain_name": "string",
        "enterprise_project_id": "string",
        "id": "string",
        "type": "string"
      }
    ],
    "service_name": "string"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM DeployCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failure_list.[N].resource
    string    Information about the resource that fails to be deployed. When WAF or ELB is deployed, this field is the resource ID. When CDN is deployed, this field is the acceleration domain name.
  failure_list.[N].failure_info
    string    Failure cause, which is generally the error code returned by the target service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure_list": [
    {
      "failure_info": "ELB.8904:certificate 982b8a6a6ebc43809d82a46ca99aaeb7 does not exist",
      "resource": "982b8a6a6ebc43809d82a46ca99aaeb7"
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
