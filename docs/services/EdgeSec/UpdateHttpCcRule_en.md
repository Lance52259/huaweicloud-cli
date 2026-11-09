# UpdateHttpCcRule

This API is used to update a CC protection rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/cc-rule/{{rule_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --rule_id
    required    string    path    CC rule ID.
  --action.category
    required    string    body    Operation type,
    - block: block.
    - pass: allow.
    - log: Only log detected attacks.
  --conditions.[N].category
    required    string    body    Protection rule field
  --conditions.[N].logic_operation
    required    string    body    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  --limit_num
    required    integer    body    Number of requests of a single user in a period
  --limit_period
    required    integer    body    Rate limit period
  --mode
    required    integer    body    CC protection rule mode. Currently, only rules of the advanced CC protection mode can be created.
    - 0: Standard. Only the protection path of a domain name can be restricted.
    - 1: Advanced. The path, IP address, cookie, header, and params fields can all be restricted.
  --name
    required    string    body    Rule name
  --priority
    required    integer    body    Priority of a CC rule. A larger value indicates a higher priority. The default value is 1.
  --tag_type
    required    string    body    Rate limiting mode.
     - ip: A website visitor is identified by the IP address.
     - cookie: A website visitor is identified by the cookie key value.
    - header: A web visitor is identified by the header.
     - other: A website visitor is identified by the Referer field (user-defined request source).
    - policy: policy-based rate limiting
    - domain: domain name-based rate limiting
    - url: URL rate limiting
  --action.detail.redirect_url
    optional    string    body    URL to which the page is redirected.
  --action.detail.response.content
    optional    string    body    Content
  --action.detail.response.content_type
    optional    string    body    Content type.
  --action.followed_action_id
    optional    string    body    Attack punishment rule ID. This parameter is available only when category is set to block.
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    - 1: all subfields
    - 2: any subfield
  --conditions.[N].contents.[N]
    optional    array<string>    body    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  --conditions.[N].index
    optional    string    body    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  --conditions.[N].size
    optional    integer    body    This field is used if the protection rule involves a threshold.
  --conditions.[N].value_list_id
    optional    string    body    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  --description
    optional    string    body    Rule description, which contains a maximum of 512 characters.
  --domain_aggregation
    optional    boolean    body    Aggregate domain name
  --lock_time
    optional    integer    body    Lock duration
  --period_type
    optional    string    body    Type of the daily effective time period. Currently, only day is supported.
  --start
    optional    integer    body    Start time of the customized effective period
  --status
    optional    integer    body    Rule enabling status
  --tag_condition.category
    optional    string    body    Protection rule field
  --tag_condition.check_all_indexes_logic
    optional    integer    body    - 1: all subfields
    - 2: any subfield
  --tag_condition.contents.[N]
    optional    array<string>    body    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  --tag_condition.index
    optional    string    body    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  --tag_condition.logic_operation
    optional    string    body    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  --tag_condition.size
    optional    integer    body    This field is used if the protection rule involves a threshold.
  --tag_condition.value_list_id
    optional    string    body    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  --tag_index
    optional    string    body    User ID. This parameter is mandatory when the rate limiting mode is user-based rate limiting (cookie or header).
    - If cookie is selected, you need to configure an attribute variable name in the cookie that can uniquely identify a web visitor based on your website requirements. This field does not support regular expressions. Only complete matches are supported. For example, if a website uses the name field in the cookie to uniquely identify a website visitor, select name.
     If header is selected, you need to configure the HTTP header that can identify web visitors based on your website requirements.
  --terminal
    optional    integer    body    End time of the customized effective period
  --time_mode
    optional    string    body    Effective mode
  --time_range.[N].end
    optional    integer    body    End time of the daily effective period
  --time_range.[N].st
    optional    integer    body    Start time of the daily effective period
  --total_num
    optional    integer    body    Number of requests of all users in a period
  --unlock_num
    optional    integer    body    Number of allow actions
  --value_case
    optional    boolean    body    Case-sensitivity. The default value is false, indicating data is stored in lower case letters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec UpdateHttpCcRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpCcRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
          {}
        ],
        "index": "string",
        "logic_operation": "string",
        "size": 0,
        "value_list_id": "string"
      }
    ],
    "description": "string",
    "domain_aggregation": true,
    "limit_num": 0,
    "limit_period": 0,
    "lock_time": 0,
    "mode": 0,
    "name": "string",
    "period_type": "day",
    "priority": 0,
    "start": 0,
    "status": 0,
    "tag_condition": {
      "category": "url",
      "check_all_indexes_logic": 0,
      "contents": [
        {}
      ],
      "index": "string",
      "logic_operation": "string",
      "size": 0,
      "value_list_id": "string"
    },
    "tag_index": "string",
    "tag_type": "ip",
    "terminal": 0,
    "time_mode": "permanent",
    "time_range": [
      {
        "end": 0,
        "st": 0
      }
    ],
    "total_num": 0,
    "unlock_num": 0,
    "value_case": true
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec UpdateHttpCcRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID
  name
    string    Rule name
  priority
    integer    Priority of a CC rule. A larger value indicates a higher priority. The default value is 1.
  policy_id
    string    ID of the policy to which the rule belongs
  policy_name
    string    Name of the policy to which the rule belongs
  timestamp
    integer    Time when a rule is created
  description
    string    Rule description
  status
    integer    Rule enabling status
  mode
    integer    Rule type (0: standard; 1: advanced)
  total_num
    integer    Number of requests of all users in a period
  limit_num
    integer    Number of requests of a single user in a period
  limit_period
    integer    Rate limit period
  lock_time
    integer    Lock duration
  tag_type
    string    Protection mode
  tag_index
    string    Protection mode tag
  tag_condition.category
    string    Protection rule field
  tag_condition.index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  tag_condition.contents.[N]
    array<string>    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  tag_condition.logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  tag_condition.value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  tag_condition.size
    integer    This field is used if the protection rule involves a threshold.
  tag_condition.check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  unlock_num
    integer    Number of allow actions
  domain_aggregation
    boolean    Aggregate domain name
  conditions.[N].category
    string    Protection rule field
  conditions.[N].index
    string    Subfield. When category is set to params, cookie, or header, this parameter is mandatory and you need to set this parameter based on the site requirements.
  conditions.[N].contents.[N]
    array<string>    Logical matching content of the condition list. This parameter is mandatory when the value of logic_operation does not end with any or all.
  conditions.[N].logic_operation
    string    Condition matching logic
    - If the field type category is url, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, or len_not_equal.
    - If the field type category is ip or ipv6, the matching logic can be equal, not_equal, equal_any, or not_equal_all.
    - If the field type category is params, cookie, or header, the matching logic can be contain, not_contain, equal, not_equal, prefix, not_prefix, suffix, not_suffix, contain_any, not_contain_all, equal_any, not_equal_all, equal_any, not_equal_all, prefix_any, not_prefix_all, suffix_any, not_suffix_all, len_greater, len_less, len_equal, len_not_equal, num_greater, num_less, num_equal, num_not_equal, exist, or not_exist.
  conditions.[N].value_list_id
    string    ID of the referenced table This parameter is mandatory when the value of logic_operation ends with any or all. In addition, the referenced table type must be the same as the category type.
  conditions.[N].size
    integer    This field is used if the protection rule involves a threshold.
  conditions.[N].check_all_indexes_logic
    integer    - 1: all subfields
    - 2: any subfield
  action.category
    string    Operation type,
    - block: block.
    - pass: allow.
    - log: Only log detected attacks.
  action.followed_action_id
    string    Attack punishment rule ID. This parameter is available only when category is set to block.
  action.detail.redirect_url
    string    URL to which the page is redirected.
  action.detail.response.content_type
    string    Content type.
  action.detail.response.content
    string    Content
  producer
    integer    Source
  time_mode
    string    Effective mode
  start
    integer    Start time of the customized effective period
  terminal
    integer    End time of the customized effective period
  period_type
    string    Type of the daily effective time period. Currently, only day is supported.
  time_range.[N].st
    integer    Start time of the daily effective period
  time_range.[N].end
    integer    End time of the daily effective period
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
