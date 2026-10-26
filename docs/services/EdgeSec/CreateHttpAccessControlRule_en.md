# CreateHttpAccessControlRule

This API is used to create a precise protection rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `POST /v1/edgesec/configuration/http/policies/{{policy_id}}/access-control-rule`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --action.category
    required    string    body    Operation type,
    - block: block.
    - pass: allow.
    - log: Only log detected attacks.
  --name
    required    string    body    Rule name
  --priority
    required    integer    body    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority. Value range: 1 to 100.
  --time_mode
    required    string    body    Effective mode
  --action.detail.redirect_url
    optional    string    body    URL to which the page is redirected.
  --action.detail.response.content
    optional    string    body    Content
  --action.detail.response.content_type
    optional    string    body    Content type.
  --action.followed_action_id
    optional    string    body    Attack punishment rule ID. This parameter is available only when category is set to block.
  --conditions.[N].category
    optional    string    body    Field type. The options are url, custom_asn, custom_geoip, robot, user-agent, ip, params, cookie, referer, header, method, request_line, request, response_code, response_length, response_time, response_header and response_body.
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    1. All subfields/2. Any subfield
  --conditions.[N].contents.[N]
    optional    array<string>    body    Content list
  --conditions.[N].index
    optional    string    body    Subfield: 
    - If the field type is url, custom_asn, custom_geoip, robot, user-agent, referer, request_line, method, request, response_code, response_length, response_time or response_body, the index parameter does not need to be passed in.
    - If the field type is params, cookie, header, or response_header and the subfield is customized, the index field is a customized subfield.
  --conditions.[N].logic_operation
    optional    string    body    Processing logic
  --conditions.[N].size
    optional    integer    body    This field is used if the protection rule involves a threshold.
  --conditions.[N].value_list_id
    optional    string    body    ID of the reference table
  --description
    optional    string    body    Rule description, which contains a maximum of 512 characters.
  --period_type
    optional    string    body    Type of the daily effective time period. Currently, only day is supported.
  --start
    optional    integer    body    Timestamp (s) when the precise protection rule takes effect. This parameter needs to be set only when time is set to true.
  --terminal
    optional    integer    body    Timestamp (s) when the precise protection rule expires. This parameter needs to be set only when time is set to true.
  --time_range.[N].end
    optional    integer    body    End time of the daily effective period
  --time_range.[N].st
    optional    integer    body    Start time of the daily effective period
  --time_zone
    optional    string    body    time zone, for example：UTC+8
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec CreateHttpAccessControlRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec CreateHttpAccessControlRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "value",
      "detail": {
        "redirect_url": "value",
        "response": {
          "content": "value",
          "content_type": "value"
        }
      },
      "followed_action_id": "value"
    },
    "conditions": [
      {
        "category": "value",
        "check_all_indexes_logic": 1,
        "contents": [
          {}
        ],
        "index": "value",
        "logic_operation": "value",
        "size": 1,
        "value_list_id": "value"
      }
    ],
    "description": "value",
    "name": "value",
    "period_type": "value",
    "priority": 1,
    "start": 1,
    "terminal": 1,
    "time_mode": "value",
    "time_range": [
      {
        "end": 1,
        "st": 1
      }
    ],
    "time_zone": "value"
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec CreateHttpAccessControlRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    array    Hit condition.
  conditions.category
    string    Field type. The options are url, custom_asn, custom_geoip, robot, user-agent, ip, params, cookie, referer, header, method, request_line, request, response_code, response_length, response_time, response_header and response_body.
  conditions.check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  conditions.contents
    array    Content list
  conditions.index
    string    Subfield: 
    - If the field type is url, custom_asn, custom_geoip, robot, user-agent, referer, request_line, method, request, response_code, response_length, response_time or response_body, the index parameter does not need to be passed in.
    - If the field type is params, cookie, header, or response_header and the subfield is customized, the index field is a customized subfield.
  conditions.logic_operation
    string    Processing logic
  conditions.size
    integer    This field is used if the protection rule involves a threshold.
  conditions.value_list_id
    string    ID of the reference table
  description
    string    Rule description.
  id
    string    Rule ID.
  name
    string    Rule name.
  policy_id
    string    ID of the policy to which the rule belongs.
  policy_name
    string    Name of the policy to which the rule belongs.
  priority
    integer    Priority
  producer
    integer    Source
  start
    integer    Effective time
  status
    integer    Rule enabling status
  terminal
    integer    Expiration time
  time
    boolean    Whether to set the effective time
  timestamp
    integer    Time when a rule is created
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
      "category": "string",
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
  "id": "string",
  "name": "string",
  "policy_id": "string",
  "policy_name": "string",
  "priority": 0,
  "producer": 0,
  "start": 0,
  "status": 0,
  "terminal": 0,
  "time": true,
  "timestamp": 0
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
