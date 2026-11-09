# BatchUpdatePrivacyRules

This API is used to batch update a data masking rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/privacy/batch-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --policy_rule_ids.[N].policy_id
    required    string    body    **Definition**
    Policy ID, which uniquely identifies a protection policy. You can obtain the policy ID by calling the **ListPolicy** API for querying the list of protection policies.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --policy_rule_ids.[N].rule_ids.[N]
    required    array<string>    body    **Definition**
    Rule ID array, including the ID of a single privacy masking rule in the current protection policy. You can obtain the rule ID by calling the API for querying the list of privacy masking rules (ListPrivacyRule).
    **Constraints**
    ID of a single rule.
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
    optional    string    body    A brief description of the rule. This parameter is optional.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchUpdatePrivacyRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchUpdatePrivacyRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "params",
    "description": "string",
    "index": "test",
    "policy_rule_ids": [
      {
        "policy_id": "4a34899ab17a4811a6da57742f69135a",
        "rule_ids": [
          {}
        ]
      }
    ],
    "url": "/admin"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchUpdatePrivacyRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_rule_ids.[N].policy_id
    string    **Definition**
    Policy ID, which uniquely identifies a protection policy.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policy_rule_ids.[N].rule_ids.[N]
    array<string>    **Definition**
    Rule ID array. IDs of rules in the current protection policy are returned.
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
  "policy_rule_ids": [
    {
      "policy_id": "4a34899ab17a4811a6da57742f69135a",
      "rule_ids": [
        "ed37d85a925d469bb01986d06291d15f"
      ]
    }
  ]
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
