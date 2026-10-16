# UpdateCertificate

This API is used to modify a certificate.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/certificate/{{certificate_id}}`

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
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - **A specific enterprise project ID**: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --name
    required    string    body    Certificate name. The value can contain a maximum of 256 characters. Only digits, letters, hyphens (-), underscores (_), and periods (.) are allowed.
  --content
    optional    string    body    Certificate file. Only certificates and private key files in PEM format are supported. The newline characters in the files must be replaced with \n.
  --key
    optional    string    body    Certificate private key. Only certificates and private key files in PEM format are supported. The newline characters in the files must be replaced with \n.
```

## Examples

1. Run `hcloud WAF UpdateCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "key": "value",
    "name": "value"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateCertificate --cli-profile=profileName --cli-jsonInput=request.json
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
  expire_time
    integer    Certificate expiration timestamp.
  timestamp
    integer    Timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "expire_time": 1596865564000,
  "id": "360f992501a64de0a65c50a64d1ca7b3",
  "name": "demo",
  "timestamp": 1650593797892
}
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
