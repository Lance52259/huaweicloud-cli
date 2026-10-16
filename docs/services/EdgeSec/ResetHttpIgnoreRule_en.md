# ResetHttpIgnoreRule

This API is used to reset a false alarm masking rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `POST /v1/edgesec/configuration/http/policies/{{policy_id}}/ignore-rule/{{rule_id}}/recount`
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
hcloud EdgeSec ResetHttpIgnoreRule --cli-profile=profileName --policy_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  advanced
    string    -
  advanced.category
    string    Field type. The value can be ip, url, params, cookie, or header.
  advanced.check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  advanced.contents
    array    Content list
  advanced.index
    string    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  advanced.logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  advanced.size
    integer    This field is used if the protection rule involves a threshold.
  advanced.value_list_id
    string    ID of the referenced table
  clear_time
    integer    Timestamp for clearing the last hit count
  conditions
    array    Hit condition
  conditions.category
    string    Field type. The value can be ip, url, params, cookie, or header.
  conditions.check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  conditions.contents
    array    Content list
  conditions.index
    string    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  conditions.logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  conditions.size
    integer    This field is used if the protection rule involves a threshold.
  conditions.value_list_id
    string    ID of the referenced table
  description
    string    Rule description
  domains
    array    Domain name list
  hit_num
    integer    Hit count
  id
    string    Rule ID
  mode
    integer    False alarm masking mode. The default value is 0, indicating the old mode.
  name
    string    Rule name
  policy_id
    string    ID of the policy to which the rule belongs
  policy_name
    string    Name of the policy to which the rule belongs
  rule
    string    Rule No.
  status
    integer    Rule enabling status
  timestamp
    integer    Time when a rule is created
  update_time
    integer    Timestamp for the last update
  url
    string    URL of the false alarm
  url_logic
    string    URL type of the masking rule (prefix or equal)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "advanced": {
    "category": "string",
    "check_all_indexes_logic": 0,
    "contents": [
      "string"
    ],
    "index": "string",
    "logic_operation": "string",
    "size": 0,
    "value_list_id": "string"
  },
  "clear_time": 0,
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
  "domains": [
    "string"
  ],
  "hit_num": 0,
  "id": "string",
  "mode": 0,
  "name": "string",
  "policy_id": "string",
  "policy_name": "string",
  "rule": "string",
  "status": 0,
  "timestamp": 0,
  "update_time": 0,
  "url": "string",
  "url_logic": "string"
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
