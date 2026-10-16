# ShowHttpAccessControlRule

This API is used to query a precise protection rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/access-control-rule/{{rule_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --rule_id
    required    string    path    Protection rule ID.
```

## Examples

```bash
hcloud EdgeSec ShowHttpAccessControlRule --cli-profile=profileName --policy_id=value --rule_id=value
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
