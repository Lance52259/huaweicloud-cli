# ListCertificates

This API is used to query the list of certificates.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/certificate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
  --exp_status
    optional    integer    query    **Definition**
    Certificate expiration status.
    **Constraints**
    N/A
    **Range**
     - **0**: not expired
     - **1**: expired
     - **2**: The certificate will expire in one month.
    
    **Default Value**
    N/A
  --host
    optional    boolean    query    Whether to obtain the domain name associated with the certificate. The default value is **false**.
     - **true**: Obtain the certificates that have been associated with domain names.
     - **false**: Obtain the certificates that have not been associated with any domain name.
  --name
    optional    string    query    Certificate name.
  --page
    optional    integer    query    Page number of the data to be returned in a query. The default value is 1, indicating that data on the first page is returned.
  --pagesize
    optional    integer    query    Number of results on each page in a pagination query. The value range is 1 to 100. The default value is **10**, indicating that each page contains 10 results.
  --query_scm
    optional    boolean    query    Whether SCM is the source service for the certificate. The value can be **true** or **false**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListCertificates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListCertificates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "exp_status": 1,
    "host": true,
    "name": "value",
    "page": 1,
    "pagesize": 1,
    "query_scm": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    string    Certificate ID.
  items.[N].name
    string    Certificate name.
  items.[N].expire_time
    integer    Certificate expiration timestamp.
  items.[N].exp_status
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
  items.[N].timestamp
    integer    Timestamp when the certificate is uploaded.
  items.[N].bind_host.[N].id
    string    Domain name ID.
  items.[N].bind_host.[N].hostname
    string    Domain name.
  items.[N].bind_host.[N].waf_type
    string    Domain name mode. **cloud**: cloud mode. **premium**: dedicated mode.
  items.[N].bind_host.[N].mode
    string    This parameter is required only in dedicated mode.
  total
    integer    Total number of certificates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "bind_host": [],
      "exp_status": 2,
      "expire_time": 1650794100000,
      "id": "dc443ca4f29c4f7e8d4adaf485be317b",
      "name": "demo",
      "timestamp": 1643181401751
    }
  ],
  "total": 1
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
