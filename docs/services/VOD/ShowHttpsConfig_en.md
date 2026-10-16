# ShowHttpsConfig

Queries the certificate configuration.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/domain/https`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    query    Domain name.
```

## Examples

```bash
hcloud VOD ShowHttpsConfig --cli-profile=profileName --project_id=value --domain=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  source
    string    Source. The value can be **user** (uploaded by the user) or **scm** (SCM certificate).
  cert_name
    string    Certificate name.
  cert_id
    string    Certificate ID. This parameter is available for SCM certificates.
  https_status
    integer    HTTPS configuration. The value **0** indicates that HTTPS is disabled, and the value **1** indicates that HTTPS is enabled.
  certificate
    string    Certificate content.
  force_redirect_https
    integer    Whether to enable forced redirection for client requests. The value **0** indicates that redirection is disabled, and the value **1** indicates that redirection is enabled.
  http2
    integer    Whether to use HTTP/2. The value **0** indicates that HTTP/2 is not used, and the value **1** indicates that HTTP/2 is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cert_id": "string",
  "cert_name": "string",
  "certificate": "string",
  "force_redirect_https": 0,
  "http2": 0,
  "https_status": 0,
  "source": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
