# DeleteCustomRule

This API is used to delete a precise protection rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/waf/policy/{{policy_id}}/custom/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud WAF DeleteCustomRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  timestamp
    integer    Timestamp when the precise protection rule is created.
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
      "contents": [
        "demo"
      ],
      "index": "demo",
      "logic_operation": "contain"
    }
  ],
  "description": "",
  "id": "2a3caa2bc9814c09ad73d02e3485b4a4",
  "name": "test",
  "policyid": "1f016cde588646aca3fb19f277c44d03",
  "priority": 50,
  "status": 1,
  "time": false,
  "timestamp": 1656495488880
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
