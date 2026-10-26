# ListBotMRules

Query all BotM rules

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    policyid
```

## Examples

```bash
hcloud WAF ListBotMRules --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    **Definition**
    Policy ID, which uniquely identifies the protection policy associated with the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tenant_id
    string    **Definition**
    Tenant ID, which uniquely identifies the tenant to which the bot protection rule belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].id
    integer    **Definition**
    Rule ID, which uniquely identifies a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].name
    string    **Definition**
    Rule name, which is used to identify a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].description
    string    **Definition**
    Rule description, which describes the function of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].features.[N]
    array<string>    **Definition**
    Rule list, which contains the specific detection features of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].category
    integer    **Definition**
    Rule category, which indicates the level-1 category of the rule; for example, **0** indicates the basic detection category.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].sub_category
    integer    **Definition**
    Rule subcategory, which indicates the level-2 category of the rule; for example, **0** indicates the known Bot subcategory.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].defense_action
    integer    **Definition**
    Protective action of the rule, which indicates the action to be taken after the rule is triggered; for example, **0** indicates that the request hit the rule will be allowed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].created_time
    integer    **Definition**
    Time when the rule was created, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].modified_time
    integer    **Definition**
    Time when the rule was updated, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  known_bot_detection.[N].status
    boolean    **Definition**
    Whether the rule is enabled. **true**: enabled; **false**: disabled.
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  known_bot_detection.[N].interaction_confidence
    integer    **Definition**
    Interaction confidence, which indicates the confidence threshold of proactive interaction detection.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].id
    integer    **Definition**
    Rule ID, which uniquely identifies a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].name
    string    **Definition**
    Rule name, which is used to identify a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].description
    string    **Definition**
    Rule description, which describes the function of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].features.[N]
    array<string>    **Definition**
    Rule list, which contains the specific detection features of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].category
    integer    **Definition**
    Rule category, which indicates the level-1 category of the rule; for example, **0** indicates the basic detection category.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].sub_category
    integer    **Definition**
    Rule subcategory, which indicates the level-2 category of the rule; for example, **0** indicates the known Bot subcategory.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].defense_action
    integer    **Definition**
    Protective action of the rule, which indicates the action to be taken after the rule is triggered; for example, **0** indicates that the request hit the rule will be allowed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].created_time
    integer    **Definition**
    Time when the rule was created, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].modified_time
    integer    **Definition**
    Time when the rule was updated, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  transparent_detection.[N].status
    boolean    **Definition**
    Whether the rule is enabled. **true**: enabled; **false**: disabled.
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  transparent_detection.[N].interaction_confidence
    integer    **Definition**
    Interaction confidence, which indicates the confidence threshold of proactive interaction detection.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.id
    integer    **Definition**
    Rule ID, which uniquely identifies a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.name
    string    **Definition**
    Rule name, which is used to identify a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.description
    string    **Definition**
    Rule description, which describes the function of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.features.[N]
    array<string>    **Definition**
    Rule list, which contains the specific detection features of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.category
    integer    **Definition**
    Rule category, which indicates the level-1 category of the rule; for example, **0** indicates the basic detection category.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.sub_category
    integer    **Definition**
    Rule subcategory, which indicates the level-2 category of the rule; for example, **0** indicates the known Bot subcategory.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.defense_action
    integer    **Definition**
    Protective action of the rule, which indicates the action to be taken after the rule is triggered; for example, **0** indicates that the request hit the rule will be allowed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.created_time
    integer    **Definition**
    Time when the rule was created, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.modified_time
    integer    **Definition**
    Time when the rule was updated, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.rule.status
    boolean    **Definition**
    Whether the rule is enabled. **true**: enabled; **false**: disabled.
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  behavior_detection.rule.interaction_confidence
    integer    **Definition**
    Interaction confidence, which indicates the confidence threshold of proactive interaction detection.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.defense_strategy.low.threshold
    integer    **Definition**
    Score threshold corresponding to the protection level. If the score reaches the threshold, the risk score threshold of the current protection level is triggered.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.defense_strategy.low.defense_action
    integer    **Definition**
    ID of the protective action corresponding to the protection level. **101**: block; **102**: allow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.defense_strategy.medium.threshold
    integer    **Definition**
    Score threshold corresponding to the protection level. If the score reaches the threshold, the risk score threshold of the current protection level is triggered.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.defense_strategy.medium.defense_action
    integer    **Definition**
    ID of the protective action corresponding to the protection level. **101**: block; **102**: allow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.defense_strategy.high.threshold
    integer    **Definition**
    Score threshold corresponding to the protection level. If the score reaches the threshold, the risk score threshold of the current protection level is triggered.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  behavior_detection.defense_strategy.high.defense_action
    integer    **Definition**
    ID of the protective action corresponding to the protection level. **101**: block; **102**: allow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  traffic_detection_conditions.[N].id
    string    **Definition**
    ID, which uniquely identifies a traffic detection condition.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  traffic_detection_conditions.[N].match_field
    string    **Definition**
    Match field (category), which identifies the type of the field for filtering traffic. For example, **url** indicates the URL path.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  traffic_detection_conditions.[N].match_field_index
    string    **Definition**
    Subfield, which is the refined dimension of the match field. If no subfield is available, leave this parameter empty.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  traffic_detection_conditions.[N].logical_operator
    string    **Definition**
    Logical operator, which indicates the logical relationship of the matching condition (for example, **contain** indicates the condition must be included.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  traffic_detection_conditions.[N].match_contents.[N]
    array<string>    **Definition**
    Match content, which is the list of specific values (for example, specific URL paths) that meet the filtering conditions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  traffic_detection_conditions.[N].value_list_res
    string    **Definition**
    Reference table ID, which is the ID of the preset match content list. If no match content list is available, leave this parameter empty.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].id
    integer    **Definition**
    Rule ID, which uniquely identifies a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].name
    string    **Definition**
    Rule name, which is used to identify a bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].description
    string    **Definition**
    Rule description, which describes the function of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].features.[N]
    array<string>    **Definition**
    Rule list, which contains the specific detection features of the bot protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].category
    integer    **Definition**
    Rule category, which indicates the level-1 category of the rule; for example, **0** indicates the basic detection category.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].sub_category
    integer    **Definition**
    Rule subcategory, which indicates the level-2 category of the rule; for example, **0** indicates the known Bot subcategory.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].defense_action
    integer    **Definition**
    Protective action of the rule, which indicates the action to be taken after the rule is triggered; for example, **0** indicates that the request hit the rule will be allowed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].created_time
    integer    **Definition**
    Time when the rule was created, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].modified_time
    integer    **Definition**
    Time when the rule was updated, in milliseconds.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  interactive_detection.[N].status
    boolean    **Definition**
    Whether the rule is enabled. **true**: enabled; **false**: disabled.
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  interactive_detection.[N].interaction_confidence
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
  "behavior_detection": {
    "defense_strategy": {
      "high": {
        "defense_action": 101,
        "threshold": 100
      },
      "low": {
        "defense_action": 101,
        "threshold": 60
      },
      "medium": {
        "defense_action": 101,
        "threshold": 90
      }
    },
    "rule": {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "string",
      "id": 0,
      "modified_time": 0,
      "name": "string",
      "status": true,
      "sub_category": 0
    }
  },
  "interactive_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "string",
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "string",
      "status": true,
      "sub_category": 0
    }
  ],
  "known_bot_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "string",
      "id": 0,
      "modified_time": 0,
      "name": "string",
      "status": true,
      "sub_category": 0
    }
  ],
  "policy_id": "string",
  "tenant_id": "string",
  "traffic_detection_conditions": [
    {
      "id": 0,
      "logical_operator": "contain",
      "match_contents": [
        "das"
      ],
      "match_field": "user-agent",
      "match_field_index": "aaa",
      "value_list_res": "aaaa"
    }
  ],
  "transparent_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "string",
      "id": 0,
      "modified_time": 0,
      "name": "string",
      "status": true,
      "sub_category": 0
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
