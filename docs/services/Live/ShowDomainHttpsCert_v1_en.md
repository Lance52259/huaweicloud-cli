# ShowDomainHttpsCert

Queries the HTTPS certificate configuration of a specified domain name

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/guard/https-cert`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    query    Streaming domain name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowDomainHttpsCert/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowDomainHttpsCert/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ShowDomainHttpsCert/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificate_format
    string    Certificate format. The default value is PEM. Currently, only PEM is supported.
  certificate
    string    Certificate
  certificate_key
    string    Private key
  force_redirect
    boolean    Whether to enable redirection. The default value is false.
  gm_certificate.source
    string    Certificate source. Options are **scm** (Cloud Certificate Manager, CCM) and **user** (default, the user's own certificate).
  gm_certificate.cert_name
    string    (Optional) SCM certificate name.
  gm_certificate.cert_id
    string    SCM certificate ID. This parameter is mandatory when the certificate source is **scm**.
  gm_certificate.sign_certificate
    string    Chinese (SM) signature certificate body
  gm_certificate.sign_certificate_key
    string    Chinese (SM) signature private key
  gm_certificate.enc_certificate
    string    Chinese (SM) encryption certificate body
  gm_certificate.enc_certificate_key
    string    Chinese (SM) encryption private key
  tls_certificate.source
    string    Certificate source. Options are **scm** (Cloud Certificate Manager, CCM) and **user** (default, the user's own certificate).
  tls_certificate.cert_name
    string    SCM certificate name. This parameter is available when the certificate source is **scm**.
  tls_certificate.cert_id
    string    SCM certificate ID. This parameter is mandatory when the certificate source is **scm**.
  tls_certificate.certificate
    string    Certificate body. This parameter is mandatory when the certificate source is **user**.
  tls_certificate.certificate_key
    string    Private key. This parameter is mandatory when the certificate source is **user**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate": "",
  "certificate_format": "PEM",
  "certificate_key": "",
  "force_redirect": false
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LIVE.100011003",
  "error_msg": "Unauthorized access to the interface, please contact the main account administrator to open the interface permissions"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "The resource to access is not exists"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LIVE.100011005",
  "error_msg": "Server internal error, please try again later or contact customer service staff to help solve"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
