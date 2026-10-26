# ListPrivacyRule

This API is used to query the list of data masking rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/privacy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID, which uniquely identifies a protection policy. You can obtain the policy ID by calling the **ListPolicy** API for querying the list of protection policies.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    You can obtain the ID by calling the **ListEnterpriseProject** API of EPS. To query resources associated with all enterprise projects in the current account, specify parameter **all_granted_eps**.
  --page
    optional    integer    query    **Definition**
    Page number of the data to be returned in a query.
    **Constraints**
    N/A
    **Range**
    The valid range of **page** depends on the total data volume and the value of **pagesize**. The value cannot be greater than the total number of pages.
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of results per page in a query.
    **Constraints**
    N/A
    **Range**
    [0, Total data volume]
    **Default Value**
    10
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListPrivacyRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListPrivacyRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListPrivacyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of rules
  items.[N].id
    string    Rule ID.
  items.[N].policyid
    string    Policy ID.
  items.[N].timestamp
    integer    Time the rule was created. The value is a 13-digit timestamp in ms.
  items.[N].status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  items.[N].url
    string    URL protected by the data masking rule. The value must be in the standard URL format, for example, /admin/xxx or /admin/\*. The combination of the backslash (\) and asterisk (*) indicates the path prefix.
  items.[N].category
    string    **Definition**
    Masked field.
    **Constraints**
    N/A
    **Range**
     - **params**: request parameters
     - **cookie**: cookie-based web visitors
     - **header**: custom HTTP headers
     - **form**: form parameters
    **Default Value**
    N/A
  items.[N].index
    string    Masked field name. Set the field name based on the masked field. The masked field will not be displayed in logs.
  items.[N].description
    string    (Optional) A description of the rule.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "category": "cookie",
      "description": "demo",
      "id": "97e4d35f375f4736a21cccfad77613eb",
      "index": "demo",
      "policyid": "38ff0cb9a10e4d5293c642bc0350fa6d",
      "status": 1,
      "timestamp": 1650533191385,
      "url": "/demo"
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
