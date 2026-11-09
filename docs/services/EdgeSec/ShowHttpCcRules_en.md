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
  total
    integer    Number of CC rules in a policy
  items.[N].id
    string    Rule ID
  items.[N].name
    string    Rule name
  items.[N].priority
    integer    Priority of a CC rule. A larger value indicates a higher priority. The default value is 1.
  items.[N].policy_id
    string    ID of the policy to which the rule belongs
  items.[N].policy_name
    string    Name of the policy to which the rule belongs
  items.[N].timestamp
    integer    Time when a rule is created
  items.[N].description
    string    Rule description
  items.[N].status
    integer    Rule enabling status
  items.[N].mode
    integer    Rule type (0: standard; 1: advanced)
  items.[N].total_num
    integer    Number of requests of all users in a period
  items.[N].limit_num
    integer    Number of requests of a single user in a period
  items.[N].limit_period
    integer    Rate limit period
  items.[N].lock_time
    integer    Lock duration
  items.[N].tag_type
    string    Protection mode
  items.[N].tag_index
    string    Protection mode tag
  items.[N].tag_condition.category
    string    Protection rule field
  items.[N].tag_condition.index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  items.[N].tag_condition.contents.[N]
    array<string>    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  items.[N].tag_condition.logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  items.[N].tag_condition.value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  items.[N].tag_condition.size
    integer    This field is used if the protection rule involves a threshold.
  items.[N].tag_condition.check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  items.[N].unlock_num
    integer    Number of allow actions
  items.[N].domain_aggregation
    boolean    Aggregate domain name
  items.[N].conditions.[N].category
    string    Protection rule field
  items.[N].conditions.[N].index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  items.[N].conditions.[N].contents.[N]
    array<string>    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  items.[N].conditions.[N].logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  items.[N].conditions.[N].value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  items.[N].conditions.[N].size
    integer    This field is used if the protection rule involves a threshold.
  items.[N].conditions.[N].check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  items.[N].action.category
    string    Operation type,
    - block: block.
    - pass: allow.
    - log: Only log detected attacks.
  items.[N].action.followed_action_id
    string    Attack punishment rule ID. This parameter is available only when category is set to block.
  items.[N].action.detail.redirect_url
    string    URL to which the page is redirected.
  items.[N].action.detail.response.content_type
    string    Content type.
  items.[N].action.detail.response.content
    string    Content
  items.[N].producer
    integer    Source
  items.[N].time_mode
    string    Effective mode
  items.[N].start
    integer    Start time of the customized effective period
  items.[N].terminal
    integer    End time of the customized effective period
  items.[N].period_type
    string    Type of the daily effective time period. Currently, only day is supported.
  items.[N].time_range.[N].st
    integer    Start time of the daily effective period
  items.[N].time_range.[N].end
    integer    End time of the daily effective period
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
