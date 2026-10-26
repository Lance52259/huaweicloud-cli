# ApplyCertificateToHost

This API is used to apply a certificate to a domain name.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/certificate/{{certificate_id}}/apply-to-hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --cloud_host_ids.[N]
    optional    array<string>    body    ID of the HTTPS domain name in cloud mode. You can obtain it by calling the **ListHost** API for querying the domain names protected in cloud mode.
  --premium_host_ids.[N]
    optional    array<string>    body    ID of the HTTPS domain name in dedicated mode. It can be obtained by calling the **ListPremiumHost** API for querying the domain names protected in dedicated mode.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ApplyCertificateToHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ApplyCertificateToHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_host_ids": [
      {}
    ],
    "premium_host_ids": [
      {}
    ]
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ApplyCertificateToHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Certificate ID.
  name
    string    Certificate name.
  timestamp
    integer    Timestamp.
  expire_time
    integer    Expiration time.
  bind_host.[N].id
    string    Domain name ID
  bind_host.[N].hostname
    string    Domain name
  bind_host.[N].waf_type
    string    WAF mode (Cloud: cloud; Dedicated: premium)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bind_host": [
    {
      "hostname": "www.demo.com",
      "id": "e350cf556da34adab1f017523d1c05ed",
      "waf_type": "cloud"
    }
  ],
  "expire_time": 1650794100000,
  "id": "3ac1402300374a63a05be68c641e92c8",
  "name": "www.abc.com",
  "timestamp": 1636343349139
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
