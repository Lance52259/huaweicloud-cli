# ShowHttpAccessControlRules

This API is used to query precise protection rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/access-control-rule`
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

Run `hcloud EdgeSec ShowHttpAccessControlRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpAccessControlRules --skeleton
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
hcloud EdgeSec ShowHttpAccessControlRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Protection rule list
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
    array    Hit condition.
  items.conditions.category
    string    Field type. The options are url, custom_asn, custom_geoip, robot, user-agent, ip, params, cookie, referer, header, method, request_line, request, response_code, response_length, response_time, response_header and response_body.
  items.conditions.check_all_indexes_logic
    integer    1. All subfields/2. Any subfield
  items.conditions.contents
    array    Content list
  items.conditions.index
    string    Subfield: 
    - If the field type is url, custom_asn, custom_geoip, robot, user-agent, referer, request_line, method, request, response_code, response_length, response_time or response_body, the index parameter does not need to be passed in.
    - If the field type is params, cookie, header, or response_header and the subfield is customized, the index field is a customized subfield.
  items.conditions.logic_operation
    string    Processing logic
  items.conditions.size
    integer    This field is used if the protection rule involves a threshold.
  items.conditions.value_list_id
    string    ID of the reference table
  items.description
    string    Rule description.
  items.id
    string    Rule ID.
  items.name
    string    Rule name.
  items.policy_id
    string    ID of the policy to which the rule belongs.
  items.policy_name
    string    Name of the policy to which the rule belongs.
  items.priority
    integer    Priority
  items.producer
    integer    Source
  items.start
    integer    Effective time
  items.status
    integer    Rule enabling status
  items.terminal
    integer    Expiration time
  items.time
    boolean    Whether to set the effective time
  items.timestamp
    integer    Time when a rule is created
  total
    integer    Number of protection rules in a policy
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
