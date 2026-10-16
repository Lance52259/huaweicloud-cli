# UpdateHttpIpGroup

This API is used to update an IP address group.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/ip-groups/{{ip_group_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip_group_id
    required    string    path    IP address group ID
  --ips
    required    string    body    IP address/range
  --name
    required    string    body    IP address group name
  --description
    optional    string    body    Remarks of the IP address group. The value contains a maximum of 512 characters.
```

## Examples

1. Run `hcloud EdgeSec UpdateHttpIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpIpGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "ips": "value",
    "name": "value"
  },
  "path": {
    "ip_group_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    IP address group remarks
  id
    string    IP address group ID.
  ips
    string    IP address/range.
  name
    string    IP address group name
  rules
    array    List of policies and rules that use the IP address group.
  rules.policy_id
    string    Policy ID.
  rules.policy_name
    string    Policy name.
  rules.rule_id
    string    Rule ID in the policy.
  rules.rule_name
    string    Rule name in the policy.
  size
    string    IP address/address segment size
  timestamp
    integer    Time when the IP address group was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "string",
  "id": "string",
  "ips": "string",
  "name": "string",
  "rules": [
    {
      "policy_id": "string",
      "policy_name": "string",
      "rule_id": "string",
      "rule_name": "string"
    }
  ],
  "size": "string",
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
