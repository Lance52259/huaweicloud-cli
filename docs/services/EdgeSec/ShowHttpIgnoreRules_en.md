# ShowHttpIgnoreRules

This API is used to query false alarm masking rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/ignore-rule`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
  --rule
    optional    string    query    Undetected module type
  --status
    optional    integer    query    Rule enabling status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowHttpIgnoreRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpIgnoreRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "page": 1,
    "pagesize": 1,
    "rule": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowHttpIgnoreRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of protection rules in a policy
  items.[N].id
    string    Rule ID
  items.[N].name
    string    Rule name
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
  items.[N].url
    string    URL of the false alarm
  items.[N].rule
    string    Rule No.
  items.[N].mode
    integer    False alarm masking mode. The default value is 0, indicating the old mode.
  items.[N].domains.[N]
    array<string>    Domain name list
  items.[N].url_logic
    string    URL type of the masking rule (prefix or equal)
  items.[N].advanced.category
    string    Field type. The value can be ip, url, params, cookie, or header.
  items.[N].advanced.index
    string    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  items.[N].advanced.contents.[N]
    array<string>    Content list
  items.[N].advanced.logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  items.[N].advanced.value_list_id
    string    ID of the referenced table
  items.[N].advanced.size
    integer    This field is used if the protection rule involves a threshold.
  items.[N].advanced.check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  items.[N].conditions.[N].category
    string    Field type. The value can be ip, url, params, cookie, or header.
  items.[N].conditions.[N].index
    string    If the field type is ip and the subfield is the client IP address, the index parameter does not exist. If the subfield type is X-Forwarded-For, set the value to x-forwarded-for. If the field type is params, header, or cookie and the subfield is of a customized type, the value of index is the custom subfield.
  items.[N].conditions.[N].contents.[N]
    array<string>    Content list
  items.[N].conditions.[N].logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is url, header, params, or cookie, equal, not_equal, contain, not_contain, prefix, not_prefix, suffix, not_suffix, regular_match, and regular_not_match are supported.
  items.[N].conditions.[N].value_list_id
    string    ID of the referenced table
  items.[N].conditions.[N].size
    integer    This field is used if the protection rule involves a threshold.
  items.[N].conditions.[N].check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  items.[N].hit_num
    integer    Hit count
  items.[N].update_time
    integer    Timestamp for the last update
  items.[N].clear_time
    integer    Timestamp for clearing the last hit count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
