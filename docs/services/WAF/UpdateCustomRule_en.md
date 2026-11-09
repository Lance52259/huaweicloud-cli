# UpdateCustomRule

This API is used to update a precise protection rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/custom/{{rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Protection policy ID. You can call the **ListPolicy** API to obtain the policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    ID of a precise protection rule. You can obtain it by calling the API for querying the list of precise protection rules (ListCustomRules).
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
  --action.category
    required    string    body    Operation type.
     - **block**: WAF blocks detected attacks.
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
  --name
    required    string    body    Rule name.
  --priority
    required    integer    body    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority. Value range: 0 to 65,535
  --time
    required    boolean    body    Time when the precise protection rule takes effect.
    - **false**: The rule takes effect immediately.
    - **true**: The rule takes effect at a customized time.
  --action.followed_action_id
    optional    string    body    ID of a known attack source rule. This parameter can be configured only when **category** is set to **block**.
  --conditions.[N].category
    optional    string    body    Field type. The options can be **url**, **user-agent**, **ip**, **params**, **cookie**, **referer**, **header**, **request_line**, **method**, or **request**.
  --conditions.[N].contents.[N]
    optional    array<string>    body    Content of the conditions. This parameter is mandatory when the suffix of **logic_operation** is not any or all.
  --conditions.[N].index
    optional    string    body    Subfield type.
     - If the field type is set to **url**, **user-agent**, **ip**, **referer**, **request_line**, **method**, or **request**, **index** can be null.
     - If the field type is set to **params**, **header**, or **cookie** and subfields are customized, **index** is set to the target custom subfield.
  --conditions.[N].logic_operation
    optional    string    body    Condition matching logic.
     - If the field type category is **url**, **user-agent**, or **referer**, the matching logic can be **contain**, **not_contain**, **equal**, **not_equal**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **contain_any**, **not_contain_all**, **equal_any**, **not_equal_all**, **equal_any**, **not_equal_all**, **prefix_any**, **not_prefix_all**, **suffix_any**, **not_suffix_all**, **len_greater**, **len_less**, **len_equal**, or **len_not_equal**.
     - If the field type category is **ip**, the matching logic can be **equal**, **not_equal**, **equal_any**, or **not_equal_all**.
     - If the field type category is **method**, the matching logic can be **equal** or **not_equal**. - If the field type category is **request_line** or **request**, the matching logic can be **len_greater**, **len_less**, **len_equal**, or **len_not_equal**.
     - If the field type category is **params**, **cookie**, or **header**, the matching logic can be **contain**, **not_contain**, **equal**, **not_equal**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **contain_any**, **not_contain_all**, **equal_any**, **not_equal_all**, **equal_any**, **not_equal_all**, **prefix_any**, **not_prefix_all**, **suffix_any**, **not_suffix_all**, **len_greater**, **len_less**, **len_equal**, **len_not_equal**, **num_greater**, **num_less**, **num_equal**, **num_not_equal**, **exist**, or **not_exist**.
  --conditions.[N].value_list_id
    optional    string    body    Reference table ID. It can be obtained by calling the API Querying the Reference Table List. This parameter is mandatory when the suffix of **logic_operation** is any or all. The reference table type must be the same as the category type.
  --description
    optional    string    body    Rule description.
  --start
    optional    integer    body    Timestamp (ms) when the precise protection rule takes effect. This parameter is mandatory only when **time** is set to **true**.
  --terminal
    optional    integer    body    Timestamp (ms) when the precise protection rule expires. This parameter is mandatory only when **time** is set to **true**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateCustomRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateCustomRule --skeleton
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
    "conditions": [
      {
        "category": "url",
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
    "priority": 0,
    "start": 0,
    "terminal": 0,
    "time": true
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
hcloud WAF UpdateCustomRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  name
    string    Rule name.
  policyid
    string    Policy ID.
  description
    string    Rule description.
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
  conditions.[N].category
    string    Field type. The options are **url**, **user-agent**, **ip**, **params**, **cookie**, **referer**, **header**, **request_line**, **method**, and **request**.
  conditions.[N].index
    string    Subfield 
     - When the field type is **url**, **user-agent**, **ip**, **refer**, **request_line**, **method**, or **request**, **index** is not required.
    - If the field type is **params**, **header**, or **cookie**, and the subfield is customized, the value of **index** is the customized subfield.
  conditions.[N].logic_operation
    string    Condition matching logic.
  conditions.[N].contents.[N]
    array<string>    Content of the conditions.
  conditions.[N].value_list_id
    string    Reference table ID.
  action.category
    string    Operation type.
     - **block**: WAF blocks detected attacks.
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
  action.followed_action_id
    string    ID of a known attack source rule. This parameter can be configured only when **category** is set to **block**.
  action_mode
    boolean    This parameter is reserved and can be ignored.
  priority
    integer    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority. Value range: 0 to 65,535
  time
    boolean    Time when the precise protection rule takes effect.
    - **false**: The rule takes effect immediately.
    - **true**: The rule takes effect at a customized time.
  start
    integer    Timestamp (ms) when the precise protection rule takes effect. This parameter is returned only when **time** is set to **true**.
  terminal
    integer    Timestamp (ms) when the precise protection rule expires. This parameter is returned only when **time** is set to **true**.
  producer
    integer    This parameter is reserved and can be ignored currently.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": {
    "category": "block"
  },
  "action_mode": false,
  "conditions": [
    {
      "category": "header",
      "index": "demo2",
      "logic_operation": "contain"
    }
  ],
  "description": "",
  "id": "2a3caa2bc9814c09ad73d02e3485b4a4",
  "policyid": "1f016cde588646aca3fb19f277c44d03",
  "priority": 50,
  "status": 1,
  "time": false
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
