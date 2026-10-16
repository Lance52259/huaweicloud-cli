# ShowCertificate

This API is used to query a certificate.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/certificate/{{certificate_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    ID of the HTTPS certificate. You can call the **ListCertificates** API to obtain the certificate ID.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
```

## Examples

```bash
hcloud WAF ShowCertificate --cli-profile=profileName --project_id=value --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Certificate ID.
  name
    string    Certificate name.
  content
    string    Certificate file, in PEM format.
  key
    string    Certificate private key, in PEM format.
  expire_time
    integer    Certificate expiration timestamp.
  exp_status
    integer    **Definition**
    Certificate expiration status.
    **Constraints**
    N/A
    **Range**
     - **0**: not expired
     - **1**: expired
     - **2**: The certificate will expire in one month.
    
    **Default Value**
    N/A
  timestamp
    integer    Timestamp when the certificate is uploaded.
  bind_host.[N].id
    string    Domain name ID.
  bind_host.[N].hostname
    string    Domain name.
  bind_host.[N].waf_type
    string    Domain name mode. **cloud**: cloud mode. **premium**: dedicated mode.
  bind_host.[N].mode
    string    This parameter is required only in dedicated mode.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"id\": \"6e2be127b79f4a418414952ad5d8c59f\",\n  \"name\": \"certificatename94319\",\n  \"content\": \"-----BEGIN CERTIFICATE-----\\n****\\n-----END CERTIFICATE-----\\n\",\n  \"key\": \"-----BEGIN RSA PRIVATE KEY-----\\n****\\n-----END RSA PRIVATE KEY-----\\n\",\n  \"timestamp\": 1650595334578,\n  \"expire_time\": 1596865564000,\n  \"bind_host\": [\n    {\n      \"id\": \"978b411657624c2db069cd5484195d1c\",\n      \"hostname\": \"www.demo.com\",\n      \"waf_type\": \"cloud\"\n    },\n   \"exp_status\": 0\n  ]\n}"
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
