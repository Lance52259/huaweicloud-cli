# UpdateHttpPolicyRuleStatus

This API is used to update a protection policy rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/{{rule_type}}/{{rule_id}}/status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --rule_id
    required    string    path    Protection policy ID.
  --rule_type
    required    string    path    Protection Rules cc-rule|access-control-rule|blocktrustip-rule|privacy-rule|ignore-rule|geoip-rule|punishment-rule
  --status
    required    integer    body    0: disabled; 1: enabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec UpdateHttpPolicyRuleStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpPolicyRuleStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": 1
  },
  "path": {
    "policy_id": "value",
    "rule_id": "value",
    "rule_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec UpdateHttpPolicyRuleStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  category
    string    Rule category.
  description
    string    Description.
  id
    string    Rule ID.
  policyid
    string    Policy ID.
  status
    integer    Rule status.
  timestamp
    number    Time when a rule is added.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "string",
  "description": "string",
  "id": "string",
  "policyid": "string",
  "status": 0,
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
