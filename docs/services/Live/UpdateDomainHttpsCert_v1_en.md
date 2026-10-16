# UpdateDomainHttpsCert

Modifies the HTTPS certificate configuration of a specified domain name.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/guard/https-cert`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --certificate
    optional    string    body    Certificate
  --certificate_format
    optional    string    body    Certificate format. The default value is PEM. Currently, only PEM is supported.
  --certificate_key
    optional    string    body    Private key
  --force_redirect
    optional    boolean    body    Whether to enable redirection. The default value is false.
  --gm_certificate.cert_id
    optional    string    body    SCM certificate ID. This parameter is mandatory when the certificate source is **scm**.
  --gm_certificate.cert_name
    optional    string    body    (Optional) SCM certificate name.
  --gm_certificate.enc_certificate
    optional    string    body    Chinese (SM) encryption certificate body
  --gm_certificate.enc_certificate_key
    optional    string    body    Chinese (SM) encryption private key
  --gm_certificate.sign_certificate
    optional    string    body    Chinese (SM) signature certificate body
  --gm_certificate.sign_certificate_key
    optional    string    body    Chinese (SM) signature private key
  --gm_certificate.source
    optional    string    body    Certificate source. Options are **scm** (Cloud Certificate Manager, CCM) and **user** (default, the user's own certificate).
  --tls_certificate.cert_id
    optional    string    body    SCM certificate ID. This parameter is mandatory when the certificate source is **scm**.
  --tls_certificate.cert_name
    optional    string    body    SCM certificate name. This parameter is available when the certificate source is **scm**.
  --tls_certificate.certificate
    optional    string    body    Certificate body. This parameter is mandatory when the certificate source is **user**.
  --tls_certificate.certificate_key
    optional    string    body    Private key. This parameter is mandatory when the certificate source is **user**.
  --tls_certificate.source
    optional    string    body    Certificate source. Options are **scm** (Cloud Certificate Manager, CCM) and **user** (default, the user's own certificate).
```

## Examples

1. Run `hcloud Live UpdateDomainHttpsCert/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateDomainHttpsCert/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "certificate": "value",
    "certificate_format": "value",
    "certificate_key": "value",
    "force_redirect": true,
    "gm_certificate": {
      "cert_id": "value",
      "cert_name": "value",
      "enc_certificate": "value",
      "enc_certificate_key": "value",
      "sign_certificate": "value",
      "sign_certificate_key": "value",
      "source": "value"
    },
    "tls_certificate": {
      "cert_id": "value",
      "cert_name": "value",
      "certificate": "value",
      "certificate_key": "value",
      "source": "value"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

```bash
hcloud Live UpdateDomainHttpsCert/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
