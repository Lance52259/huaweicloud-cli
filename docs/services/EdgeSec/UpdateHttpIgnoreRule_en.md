# UpdateHttpIgnoreRule

This API is used to update a false alarm masking rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/ignore-rule/{{rule_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --rule_id
    required    string    path    Protection rule ID.
  --conditions.[N].category
    required    string    body    Field type. The value can be ip, url, params, cookie, or header.
  --conditions.[N].contents.[N]
    required    array<string>    body    Content list
  --conditions.[N].logic_operation
    required    string    body    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  --domains.[N]
    required    array<string>    body    Domain name or website to e protect. If the array length is 0, the rule takes effect for all domain names or websites.
  --mode
    required    integer    body    False alarm masking mode. The default value is 0, indicating the old mode.
  --rule
    required    string    body    Rule to be masked. One or more rules can be masked. Use semicolons (;) to separate multiple rules.
    - To mask a built-in tule, set the parameter to the rule ID. You can query the rule ID by navigating to Policies > Policy Name > Basic Web Protection > Advanced Settings > Protection Rules on the WAF console. The rule ID is also available in event details.
    - To mask a type of basic web protection rule needs, set this parameter to the name of the rule. xss: XSS attack; webshell: website Trojan; vuln: other types of attack; sqli: SQL injection attack; robot: malicious crawler; rfi: remote file inclusion; lfi: local file inclusion; cmdi: command injection attack
    - To mask the entire basic web protection module, set the parameter to all.
    - To mask all detection modules, set the parameter to bypass.
  --advanced.category
    optional    string    body    Field type. The value can be ip, url, params, cookie, or header.
  --advanced.check_all_indexes_logic
    optional    integer    body    1. All subfields/2. Any subfield
  --advanced.contents.[N]
    optional    array<string>    body    Content list
  --advanced.index
    optional    string    body    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  --advanced.logic_operation
    optional    string    body    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  --advanced.size
    optional    integer    body    This field is used if the protection rule involves a threshold.
  --advanced.value_list_id
    optional    string    body    ID of the referenced table
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    1. All subfields/2. Any subfield
  --conditions.[N].index
    optional    string    body    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  --conditions.[N].size
    optional    integer    body    This field is used if the protection rule involves a threshold.
  --conditions.[N].value_list_id
    optional    string    body    ID of the referenced table
  --description
    optional    string    body    Rule description, which contains a maximum of 512 characters.
  --name
    optional    string    body    Rule name
  --status
    optional    integer    body    Rule enabling status
  --url
    optional    string    body    URL of the false alarm
  --url_logic
    optional    string    body    URL type of the masking rule (prefix or equal)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec UpdateHttpIgnoreRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpIgnoreRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "advanced": {
      "category": "string",
      "check_all_indexes_logic": 0,
      "contents": [
        {}
      ],
      "index": "string",
      "logic_operation": "string",
      "size": 0,
      "value_list_id": "string"
    },
    "conditions": [
      {
        "category": "string",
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
    "domains": [
      {}
    ],
    "mode": 0,
    "name": "string",
    "rule": "string",
    "status": 0,
    "url": "string",
    "url_logic": "string"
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
hcloud EdgeSec UpdateHttpIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID
  name
    string    Rule name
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
  url
    string    URL of the false alarm
  rule
    string    Rule No.
  mode
    integer    False alarm masking mode. The default value is 0, indicating the old mode.
  domains.[N]
    array<string>    Domain name list
  url_logic
    string    URL type of the masking rule (prefix or equal)
  advanced.category
    string    Field type. The value can be ip, url, params, cookie, or header.
  advanced.index
    string    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  advanced.contents.[N]
    array<string>    Content list
  advanced.logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  advanced.value_list_id
    string    ID of the referenced table
  advanced.size
    integer    This field is used if the protection rule involves a threshold.
  advanced.check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  conditions.[N].category
    string    Field type. The value can be ip, url, params, cookie, or header.
  conditions.[N].index
    string    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  conditions.[N].contents.[N]
    array<string>    Content list
  conditions.[N].logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  conditions.[N].value_list_id
    string    ID of the referenced table
  conditions.[N].size
    integer    This field is used if the protection rule involves a threshold.
  conditions.[N].check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  hit_num
    integer    Hit count
  update_time
    integer    Timestamp for the last update
  clear_time
    integer    Timestamp for clearing the last hit count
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
