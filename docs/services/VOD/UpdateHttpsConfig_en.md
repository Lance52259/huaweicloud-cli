# UpdateHttpsConfig

Configures HTTPS certificates for domain names.

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/asset/domain/https`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    body    Acceleration domain name, which is restricted by the domain name length of Huawei Cloud CDN.
  --cert_id
    optional    string    body    SCM certificate ID. This parameter is mandatory for SCM certificates. The ID contains 16 characters.
  --cert_name
    optional    string    body    Certificate name. This parameter is optional for SCM certificates. If it is left blank, the certificate name on SCM is used by default. If it is specified, the name must contain at least three characters.
  --certificate
    optional    string    body    Certificate content. This parameter is mandatory if the certificate source is set to **user**. This parameter is optional if the certificate source is set to **scm**.
  --force_redirect_https
    optional    integer    body    Whether to enable forced redirection for client requests. The value **0** indicates that redirection is disabled, and the value **1** indicates that redirection is enabled. If this parameter is not specified, the default value **0** is used.
  --http2
    optional    integer    body    Whether to use HTTP/2. The value **0** indicates that HTTP/2 is not used, and the value **1** indicates that HTTP/2 is used. If this parameter is not specified, the default value **0** is used.
  --https_status
    optional    integer    body    HTTPS configuration. The value **0** indicates that HTTPS is disabled, and the value **1** indicates that HTTPS is enabled. The default value is **0**.
  --private_key
    optional    string    body    Private key. This parameter is mandatory if the certificate source is set to **user**. This parameter is optional if the certificate source is set to **scm**.
  --source
    optional    string    body    Source. The value can be **user** (uploaded by the user) or **scm** (SCM certificate). The default value is **user**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD UpdateHttpsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateHttpsConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cert_id": "string",
    "cert_name": "string",
    "certificate": "string",
    "domain": "string",
    "force_redirect_https": 0,
    "http2": 0,
    "https_status": 0,
    "private_key": "string",
    "source": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD UpdateHttpsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
