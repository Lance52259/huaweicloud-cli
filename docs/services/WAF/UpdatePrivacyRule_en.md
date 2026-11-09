# UpdatePrivacyRule

This API is used to update a data masking rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/privacy/{{rule_id}}`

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
  --rule_id
    required    string    path    **Definition**
    Privacy masking rule ID. You can obtain the rule ID by calling the API for querying the list of privacy masking rules (ListPrivacyRule).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --category
    required    string    body    **Definition**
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
  --index
    required    string    body    **Definition**
    Masked field. A masked field will not be displayed in logs.
    **Constraints**
    The length cannot exceed 2048 bytes.
    **Range**
    N/A
    **Default Value**
    N/A
  --url
    required    string    body    **Definition**
    URL protected by the data masking rule. The value must be in the standard URL format, for example, /admin/xxx or /admin/\*. The characters \* indicate a wildcard, which is used to match all sub-paths under the path prefix. For example, if you have a path prefix /admin/, it will match all URL paths starting with /admin/. If the URL parameter is set to /admin/\*, all URL paths starting with /admin/ will match the rule.
    **Constraints**
    Standard URL string or URL prefix string for matching
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    (Optional) A description of the rule.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdatePrivacyRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePrivacyRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "params",
    "description": "string",
    "index": "string",
    "url": "string"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdatePrivacyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  policyid
    string    Policy ID.
  timestamp
    integer    Time the rule was created. The value is a 13-digit timestamp in ms.
  status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  url
    string    URL protected by the data masking rule. The value must be in the standard URL format, for example, /admin/xxx or /admin/\*. The combination of the backslash (\) and asterisk (*) indicates the path prefix.
  category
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
  index
    string    Masked field name. Set the field name based on the masked field. The masked field will not be displayed in logs.
  description
    string    (Optional) A description of the rule.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "cookie",
  "description": "demo",
  "id": "97e4d35f375f4736a21cccfad77613eb",
  "index": "demo1",
  "policyid": "38ff0cb9a10e4d5293c642bc0350fa6d",
  "status": 1,
  "timestamp": 1782790485307,
  "url": "/demo"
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
