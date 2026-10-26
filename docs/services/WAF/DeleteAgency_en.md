# DeleteAgency

This API is used to delete a proxy for a dedicated engine.

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/premium-waf/agency`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --purged
    optional    boolean    query    **Definition**
    If **purged** is set to **true**, the **premium_waf_svc_trust** agency created in IAM will be deleted. If **purged** is set to **false**, the **premium_waf_svc_trust** agency created in IAM will not be deleted.
    **Constraints**
    N/A
    **Range**
    - true
    - **false**
    **Default Value**
    N/A
  --role_id_list
    optional    array<string>    query    **Definition**
    ID of the proxy to be deleted.
    **Constraints**
    N/A
    **Range**
    To query the ID, you can call the API for querying dedicated engine proxies.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF DeleteAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF DeleteAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "purged": true,
    "role_id_list": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF DeleteAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Proxy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Proxy name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  version
    string    **Definition**
    Version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  duration
    string    **Definition**
    Time period when the proxy exists.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  domain_id
    string    **Definition**
    Domain ID of the proxy.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  is_valid
    boolean    **Definition**
    Whether the proxy is valid.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "0ee78615ca08419f81f539d97c9ee353",
  "duration": "FOREVER",
  "id": "dec6f38f0cdf4592a326a4e8c7cf78f0",
  "is_valid": true,
  "name": "premium_waf_svc_trust",
  "version": "V1"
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
