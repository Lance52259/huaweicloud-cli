# ShowBotMRule

Query BotM single rule details

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager/{{rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    policyid
  --rule_id
    required    string    path    ruleid
```

## Examples

```bash
hcloud WAF ShowBotMRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Rule ID, which uniquely identifies a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Rule name, which is used to identify a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Rule description, which describes the function of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  features.[N]
    array<string>    **Definition**
    Rule list, which contains the specific detection features of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  category
    integer    **Definition**
    Rule category, which indicates the level-1 category of the rule; for example, **0** indicates the basic detection category.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  sub_category
    integer    **Definition**
    Rule subcategory, which indicates the level-2 category of the rule; for example, **0** indicates the known Bot subcategory.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  defense_action
    integer    **Definition**
    Protective action of the rule, which indicates the action to be taken after the rule is triggered; for example, **0** indicates that the request hit the rule will be allowed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  created_time
    integer    **Definition**
    Time when the rule was created, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  modified_time
    integer    **Definition**
    Time when the rule was updated, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    boolean    **Definition**
    Whether the rule is enabled. **true**: enabled; **false**: disabled.
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  interaction_confidence
    integer    **Definition**
    Interaction confidence, which indicates the confidence threshold of proactive interaction detection.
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
  "category": 0,
  "created_time": 0,
  "defense_action": 0,
  "description": "string",
  "features": [
    "spider0",
    "spider1"
  ],
  "id": 0,
  "modified_time": 0,
  "name": "string",
  "status": true,
  "sub_category": 0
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
