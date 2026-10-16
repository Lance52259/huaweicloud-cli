# ShowHttpPunishmentRules

This API is used to query known attack source rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/punishment-rule`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
```

## Examples

```bash
hcloud EdgeSec ShowHttpPunishmentRules --cli-profile=profileName --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Protection rule list
  items.block_time
    integer    Blocking duration.
  items.category
    string    Blocking type. The options are as follows: long_ip_block (long-time IP address blocking), long_cookie_block (long-time cookie blocking), long_params_block (long-time parameter blocking), and short_ip_block (short-time IP address blocking). short_cookie_block (short-time cookie blocking) and short_params_block (short-time parameter blocking)
  items.description
    string    Rule description
  items.id
    string    Rule ID
  items.policy_id
    string    ID of the policy to which the rule belongs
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
      "block_time": 0,
      "category": "string",
      "description": "string",
      "id": "string",
      "policy_id": "string",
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
