# CreateHttpPunishmentRule

This API is used to create a known attack source rule.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `POST /v1/edgesec/configuration/http/policies/{{policy_id}}/punishment-rule`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --block_time
    required    integer    body    Blocking duration. If the prefix of the attack penalty type is long, the value range of block_time is 301-1800. If the prefix of the attack penalty type is short, the value range of block_time is 0-300.
  --category
    required    string    body    Blocking type. The options are as follows: long_ip_block (long-time IP address blocking), long_cookie_block (long-time cookie blocking), long_params_block (long-time parameter blocking), and short_ip_block (short-time IP address blocking). short_cookie_block (short-time cookie blocking) and short_params_block (short-time parameter blocking)
  --description
    optional    string    body    Rule description, which contains a maximum of 512 characters.
```

## Examples

1. Run `hcloud EdgeSec CreateHttpPunishmentRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec CreateHttpPunishmentRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "block_time": 1,
    "category": "value",
    "description": "value"
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud EdgeSec CreateHttpPunishmentRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  block_time
    integer    Blocking duration.
  category
    string    Blocking type. The options are as follows: long_ip_block (long-time IP address blocking), long_cookie_block (long-time cookie blocking), long_params_block (long-time parameter blocking), and short_ip_block (short-time IP address blocking). short_cookie_block (short-time cookie blocking) and short_params_block (short-time parameter blocking)
  description
    string    Rule description
  id
    string    Rule ID
  policy_id
    string    ID of the policy to which the rule belongs
  timestamp
    integer    Time when a rule is created
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "block_time": 0,
  "category": "string",
  "description": "string",
  "id": "string",
  "policy_id": "string",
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
