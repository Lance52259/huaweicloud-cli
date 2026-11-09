# BatchUpdateIpReputationRules

This API is used to batch update threat intelligence rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/ip-reputation/batch-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action.category
    required    string    body    **Definition**
    Action type
    **Constraints**
    N/A
    **Range**
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
     - **block**: WAF blocks detected attacks.
    **Default Value**
    N/A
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
    Rule ID array, including the ID of a single threat intelligence rule in the current protection policy. You can obtain the rule ID by calling the API for querying the list of threat intelligence rules (ListIpReputationRules).
    
    **Constraints**
    ID of a single rule.
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N]
    required    array<string>    body    **Definition**
    Tag item, which is the specific intelligence identifier, for example, AliCloud.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Reputation type (currently, only IDC is supported).
    **Constraints**
    N/A
    **Range**
    - idc 
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Rule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchUpdateIpReputationRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchUpdateIpReputationRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "log"
    },
    "description": "description",
    "name": "name",
    "policy_rule_ids": [
      {
        "policy_id": "string",
        "rule_ids": [
          {}
        ]
      }
    ],
    "tags": [
      {}
    ],
    "type": "idc"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchUpdateIpReputationRules --cli-profile=profileName --cli-jsonInput=request.json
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
