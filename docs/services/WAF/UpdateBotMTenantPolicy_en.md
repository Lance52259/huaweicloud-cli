# UpdateBotMTenantPolicy

Update BOTM policy (user identifier)

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    policyid
  --scenario_annotations.[N].request_inspection.email
    optional    string    body    Email field path (optional)
  --scenario_annotations.[N].request_inspection.password
    optional    string    body    Password field path
  --scenario_annotations.[N].request_inspection.payload_type
    optional    string    body    Request Payload type (JSON/FORM_URLENCODED)
  --scenario_annotations.[N].request_inspection.phone
    optional    string    body    Phone number field path (optional)
  --scenario_annotations.[N].request_inspection.username
    optional    string    body    Username field path
  --scenario_annotations.[N].response_inspection.component_type
    optional    string    body    Component indicating success or failure in response (JSON/STATUS_CODE)
  --scenario_annotations.[N].response_inspection.fail.[N]
    optional    array<string>    body    Failure response determination (optional)
  --scenario_annotations.[N].response_inspection.json_path
    optional    string    body    JSON path (required when JSON)
  --scenario_annotations.[N].response_inspection.success.[N]
    optional    array<string>    body    Success response determination (optional)
  --scenario_annotations.[N].scenario_type
    optional    string    body    Scenario type (LOGIN/REGISTER/CUSTOM)
  --scenario_annotations.[N].url_match.operator
    optional    string    body    Matching operator (EQUAL/CONTAIN)
  --scenario_annotations.[N].url_match.value
    optional    string    body    Matching value (URL or URL fragment)
  --user_tag.match_field
    optional    string    body    -
  --user_tag.match_field_index
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateBotMTenantPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateBotMTenantPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "scenario_annotations": [
      {
        "request_inspection": {
          "email": "string",
          "password": "string",
          "payload_type": "JSON",
          "phone": "string",
          "username": "string"
        },
        "response_inspection": {
          "component_type": "JSON",
          "fail": [
            {}
          ],
          "json_path": "string",
          "success": [
            {}
          ]
        },
        "scenario_type": "LOGIN",
        "url_match": {
          "operator": "EQUAL",
          "value": "string"
        }
      }
    ],
    "user_tag": {
      "match_field": "string",
      "match_field_index": "string"
    }
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateBotMTenantPolicy --cli-profile=profileName --cli-jsonInput=request.json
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
        "defense_action": 0,
        "threshold": 0
      },
      "low": {
        "defense_action": 0,
        "threshold": 0
      },
      "medium": {
        "defense_action": 0,
        "threshold": 0
      }
    },
    "rule": {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
    }
  },
  "interactive_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
    }
  ],
  "known_bot_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
    }
  ],
  "policy_id": "string",
  "tenant_id": "string",
  "traffic_detection_conditions": [
    {
      "id": "",
      "logical_operator": "contain",
      "match_contents": [
        "aa"
      ],
      "match_field": "url",
      "match_field_index": "string",
      "value_list_res": "55454"
    }
  ],
  "transparent_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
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
