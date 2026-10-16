# UpdateHttpPolicyRuleStatus

This API is used to update a protection policy rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/policies/{{policy_id}}/{{rule_type}}/{{rule_id}}/status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud EdgeSec UpdateHttpPolicyRuleStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpPolicyRuleStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud EdgeSec UpdateHttpPolicyRuleStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
