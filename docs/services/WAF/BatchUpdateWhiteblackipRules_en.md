# BatchUpdateWhiteblackipRules

This API is used to batch update blacklist and whitelist rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/whiteblackip/batch-update`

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
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --name
    required    string    body    **Definition**
    Rule name.
    **Constraints**
    Length range: [1, 256]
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
    Rule ID array, including the ID of a single blacklist or whitelist rule in the current protection policy. You can obtain the rule ID by calling the API for querying the list of blacklist and whitelist rules (ListWhiteblackipRule).
    **Constraints**
    ID of a single rule.
    **Range**
    N/A
    **Default Value**
    N/A
  --white
    required    integer    body    **Definition**
    Protective action.
    **Constraints**
    N/A
    **Range**
     - **0**: WAF blocks the requests that hit the rule.
     - **1**: WAF allows the requests that hit the rule.
     - **2**: WAF only logs the requests that hit the rule.
    **Default Value**
    N/A
  --addr
    optional    string    body    **Definition**
    IP address or IP address segment. Example: 42.123.120.66 or 42.123.120.0/16
    **Constraints**
    Either **addr** or **ip_group_id** must be specified. If both are specified, **addr** takes precedence.
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    Description of the blacklist or whitelist rule.
  --ip_group_id
    optional    string    body    **Definition**
    ID of an IP address group. You can go to the console and add an IP address group on the **Objects** > **Address Groups** page.
    **Constraints**
    Either **addr** or **ip_group_id** must be specified. If both are specified, **addr** takes precedence.
    **Range**
    N/A
    **Default Value**
    N/A
  --start
    optional    integer    body    Time when the rule starts to take effect. This field is valid only when the effective mode is set to **customize**. Enter a timestamp.
  --terminal
    optional    integer    body    Time when the rule becomes invalid. This field is valid only when the effective mode is set to **customize**. Enter a timestamp.
  --time_mode
    optional    string    body    **Definition**
    Activation mode
    **Constraints**
    N/A
    **Range**
    - **permanent**: The rule takes effect immediately.
    - **customize**: The rule takes effect at a specified time.
    **Default Value**
    permanent
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchUpdateWhiteblackipRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchUpdateWhiteblackipRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "addr": "string",
    "description": "string",
    "ip_group_id": "string",
    "name": "string",
    "policy_rule_ids": [
      {
        "policy_id": "string",
        "rule_ids": [
          {}
        ]
      }
    ],
    "start": 0,
    "terminal": 0,
    "time_mode": "permanent",
    "white": 0
  },
  "path": {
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
hcloud WAF BatchUpdateWhiteblackipRules --cli-profile=profileName --cli-jsonInput=request.json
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
