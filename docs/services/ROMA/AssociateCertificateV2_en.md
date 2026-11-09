# AssociateCertificateV2

When you create an API to be accessed through HTTPS, you must add an SSL certificate to the independent domain name that has been bound to the group the API belongs to.
 This API is used to add a certificate to a specific domain name.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}/certificate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Domain ID.
  --group_id
    required    string    path    API group ID.
  --instance_id
    required    string    path    Instance ID.
  --cert_content
    required    string    body    Certificate content.
  --name
    required    string    body    Certificate name. The value contains 4 to 50 characters, including letters, digits, and underscores (_). The value must start with a letter.
  --private_key
    required    string    body    Private key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA AssociateCertificateV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA AssociateCertificateV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cert_content": "example",
    "name": "test_ssl",
    "private_key": "example"
  },
  "path": {
    "domain_id": "value",
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA AssociateCertificateV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    Domain ID.
  min_ssl_version
    string    Minimum SSL version supported.
  status
    integer    CNAME resolution status.
     - 1: not parsed
     - 2: parsing
     - 3: parsing succeeded
     - 4: parsing failed
  url_domain
    string    Custom domain name.
  ssl_id
    string    Certificate ID.
  ssl_name
    string    Certificate name.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": " f6bb84ccf1c34035878aa51b7253b21c",
  "ssl_id": "a27be832f2e9441c8127fe48e3b5ac67",
  "ssl_name": "cert_demo",
  "status": 3,
  "url_domain": "www.example.com"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
