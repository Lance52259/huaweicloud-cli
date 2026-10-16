# ShowHttpCcRule

This API is used to query a CC rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/cc-rule/{{rule_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --rule_id
    required    string    path    CC rule ID.
```

## Examples

```bash
hcloud EdgeSec ShowHttpCcRule --cli-profile=profileName --policy_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    -
  action.category
    string    Operation type,
    - block: block.
    - pass: allow.
    - log: Only log detected attacks.
  action.detail
    string    -
  action.detail.redirect_url
    string    URL to which the page is redirected.
  action.detail.response
    string    -
  action.detail.response.content
    string    Content
  action.detail.response.content_type
    string    Content type.
  action.followed_action_id
    string    Attack punishment rule ID. This parameter is available only when category is set to block.
  conditions
    array    The parameters in the condition list are complex and are cascaded. Add a false alarm masking rule on the console. Press F12 to view the request parameters whose path suffix is /cc-rule and method is POST.
  conditions.category
    string    Protection rule field
  conditions.check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  conditions.contents
    array    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  conditions.index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  conditions.logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  conditions.size
    integer    This field is used if the protection rule involves a threshold.
  conditions.value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  description
    string    Rule description
  domain_aggregation
    boolean    Aggregate domain name
  id
    string    Rule ID
  limit_num
    integer    Number of requests of a single user in a period
  limit_period
    integer    Rate limit period
  lock_time
    integer    Lock duration
  mode
    integer    Rule type (0: standard; 1: advanced)
  name
    string    Rule name
  period_type
    string    Type of the daily effective time period. Currently, only day is supported.
  policy_id
    string    ID of the policy to which the rule belongs
  policy_name
    string    Name of the policy to which the rule belongs
  priority
    integer    Priority of a CC rule. A larger value indicates a higher priority. The default value is 1.
  producer
    integer    Source
  start
    integer    Start time of the customized effective period
  status
    integer    Rule enabling status
  tag_condition
    string    -
  tag_condition.category
    string    Protection rule field
  tag_condition.check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  tag_condition.contents
    array    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  tag_condition.index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  tag_condition.logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  tag_condition.size
    integer    This field is used if the protection rule involves a threshold.
  tag_condition.value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  tag_index
    string    Protection mode tag
  tag_type
    string    Protection mode
  terminal
    integer    End time of the customized effective period
  time_mode
    string    Effective mode
  time_range
    array    Daily effective time period
  time_range.end
    integer    End time of the daily effective period
  time_range.st
    integer    Start time of the daily effective period
  timestamp
    integer    Time when a rule is created
  total_num
    integer    Number of requests of all users in a period
  unlock_num
    integer    Number of allow actions
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": {
    "category": "string",
    "detail": {
      "redirect_url": "string",
      "response": {
        "content": "string",
        "content_type": "string"
      }
    },
    "followed_action_id": "string"
  },
  "conditions": [
    {
      "category": "url",
      "check_all_indexes_logic": 0,
      "contents": [
        "string"
      ],
      "index": "string",
      "logic_operation": "string",
      "size": 0,
      "value_list_id": "string"
    }
  ],
  "description": "string",
  "domain_aggregation": true,
  "id": "string",
  "limit_num": 0,
  "limit_period": 0,
  "lock_time": 0,
  "mode": 0,
  "name": "string",
  "period_type": "string",
  "policy_id": "string",
  "policy_name": "string",
  "priority": 0,
  "producer": 0,
  "start": 0,
  "status": 0,
  "tag_condition": {
    "category": "url",
    "check_all_indexes_logic": 0,
    "contents": [
      "string"
    ],
    "index": "string",
    "logic_operation": "string",
    "size": 0,
    "value_list_id": "string"
  },
  "tag_index": "string",
  "tag_type": "string",
  "terminal": 0,
  "time_mode": "string",
  "time_range": [
    {
      "end": 0,
      "st": 0
    }
  ],
  "timestamp": 0,
  "total_num": 0,
  "unlock_num": 0
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
