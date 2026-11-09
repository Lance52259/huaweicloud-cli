# CreateCertificate

This API is used to upload a certificate.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/certificate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --verify_cert_key
    optional    boolean    query    Whether to verify the certificate and private key. **true**: yes; **false**: no.
  --content
    required    string    body    Certificate file. Only certificates and private key files in PEM format are supported. The newline characters in the files must be replaced with \n. The following is an example.
  --key
    required    string    body    Certificate private key. Only certificates and private key files in PEM format are supported. The newline characters in the files must be replaced with \n. The following is an example.
  --name
    required    string    body    Certificate name. The value can contain a maximum of 256 characters. Only digits, letters, hyphens (-), underscores (_), and periods (.) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "key": "string",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "verify_cert_key": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF CreateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
{
  "expire_time": 1682394560000,
  "id": "64af92e2087d49cbabc233e9bdc761b7",
  "name": "testly",
  "timestamp": 1658994431596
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
