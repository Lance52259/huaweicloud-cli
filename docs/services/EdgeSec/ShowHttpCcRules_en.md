# ShowHttpCcRules

This API is used to query the CC attack defense rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/cc-rule`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --name
    optional    string    query    Rule name
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowHttpCcRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpCcRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowHttpCcRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    CC rule list
  items.action
    string    -
  items.action.category
    string    Operation type,
    - block: block.
    - pass: allow.
    - log: Only log detected attacks.
  items.action.detail
    string    -
  items.action.detail.redirect_url
    string    URL to which the page is redirected.
  items.action.detail.response
    string    -
  items.action.detail.response.content
    string    Content
  items.action.detail.response.content_type
    string    Content type.
  items.action.followed_action_id
    string    Attack punishment rule ID. This parameter is available only when category is set to block.
  items.conditions
    array    The parameters in the condition list are complex and are cascaded. Add a false alarm masking rule on the console. Press F12 to view the request parameters whose path suffix is /cc-rule and method is POST.
  items.conditions.category
    string    Protection rule field
  items.conditions.check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  items.conditions.contents
    array    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  items.conditions.index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  items.conditions.logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  items.conditions.size
    integer    This field is used if the protection rule involves a threshold.
  items.conditions.value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  items.description
    string    Rule description
  items.domain_aggregation
    boolean    Aggregate domain name
  items.id
    string    Rule ID
  items.limit_num
    integer    Number of requests of a single user in a period
  items.limit_period
    integer    Rate limit period
  items.lock_time
    integer    Lock duration
  items.mode
    integer    Rule type (0: standard; 1: advanced)
  items.name
    string    Rule name
  items.period_type
    string    Type of the daily effective time period. Currently, only day is supported.
  items.policy_id
    string    ID of the policy to which the rule belongs
  items.policy_name
    string    Name of the policy to which the rule belongs
  items.priority
    integer    Priority of a CC rule. A larger value indicates a higher priority. The default value is 1.
  items.producer
    integer    Source
  items.start
    integer    Start time of the customized effective period
  items.status
    integer    Rule enabling status
  items.tag_condition
    string    -
  items.tag_condition.category
    string    Protection rule field
  items.tag_condition.check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  items.tag_condition.contents
    array    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  items.tag_condition.index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  items.tag_condition.logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  items.tag_condition.size
    integer    This field is used if the protection rule involves a threshold.
  items.tag_condition.value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  items.tag_index
    string    Protection mode tag
  items.tag_type
    string    Protection mode
  items.terminal
    integer    End time of the customized effective period
  items.time_mode
    string    Effective mode
  items.time_range
    array    Daily effective time period
  items.time_range.end
    integer    End time of the daily effective period
  items.time_range.st
    integer    Start time of the daily effective period
  items.timestamp
    integer    Time when a rule is created
  items.total_num
    integer    Number of requests of all users in a period
  items.unlock_num
    integer    Number of allow actions
  total
    integer    Number of CC rules in a policy
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "total": 0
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
