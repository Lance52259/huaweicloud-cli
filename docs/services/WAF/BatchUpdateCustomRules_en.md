# BatchUpdateCustomRules

This API is used to batch update precise protection rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/custom/batch-update`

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
    Rule ID array, including the ID of a single precise protection rule in the current protection policy. You can obtain the rule ID by calling the API for querying the list of precise protection rules (ListCustomRules).
    **Constraints**
    ID of a single rule.
    **Range**
    N/A
    **Default Value**
    N/A
  --action.category
    optional    string    body    Operation type.
     - **block**: WAF blocks detected attacks.
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
  --action.followed_action_id
    optional    string    body    ID of a known attack source rule. This parameter can be configured only when **category** is set to **block**.
  --action_mode
    optional    boolean    body    Reserved parameter, which can be ignored.
  --conditions.[N].category
    optional    string    body    Field type. The options are **url**, **user-agent**, **ip**, **params**, **cookie**, **referer**, **header**, **request_line**, **method**, and **request**.
  --conditions.[N].contents.[N]
    optional    array<string>    body    Content of the matching condition.
  --conditions.[N].index
    optional    string    body    Subfield:
    - If the field type is **url**, **user-agent**, **ip**, **refer**, **request_line**, **method**, or **request**, **index** is not required.
     - If the field type is **params**, **header**, or **cookie** and the subfield is customized, the value of **index** is the customized subfield.
  --conditions.[N].logic_operation
    optional    string    body    Condition matching logic.
  --conditions.[N].value_list_id
    optional    string    body    ID of the reference table.
  --description
    optional    string    body    Rule description.
  --name
    optional    string    body    Rule name.
  --priority
    optional    integer    body    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority. Value range: 0 to 65,535
  --producer
    optional    integer    body    Object for creating a rule. This parameter is reserved for future function expansion. Ignore it currently.
  --start
    optional    integer    body    Timestamp (s) when the precise protection rule takes effect. This parameter is returned only when **time** is **true**.
  --status
    optional    integer    body    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  --terminal
    optional    integer    body    Timestamp (s) when the precise protection rule expires. This parameter is returned only when **time** is **true**.
  --time
    optional    boolean    body    Time when the precise protection rule takes effect.
    - **false**: The rule takes effect immediately.
     - **true**: The rule takes effect at a customized time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchUpdateCustomRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchUpdateCustomRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "block",
      "followed_action_id": "string"
    },
    "action_mode": true,
    "conditions": [
      {
        "category": "string",
        "contents": [
          {}
        ],
        "index": "string",
        "logic_operation": "string",
        "value_list_id": "string"
      }
    ],
    "description": "string",
    "name": "string",
    "policy_rule_ids": [
      {
        "policy_id": "string",
        "rule_ids": [
          {}
        ]
      }
    ],
    "priority": 0,
    "producer": 0,
    "start": 0,
    "status": 0,
    "terminal": 0,
    "time": true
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
hcloud WAF BatchUpdateCustomRules --cli-profile=profileName --cli-jsonInput=request.json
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
