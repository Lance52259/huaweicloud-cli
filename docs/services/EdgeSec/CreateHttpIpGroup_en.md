# CreateHttpIpGroup

This API is used to create an IP address group.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `POST /v1/edgesec/configuration/http/ip-groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ips
    required    string    body    IP address or IP address segment. Use commas (,) to separate multiple IP addresses or IP address segments. A maximum of 200 IP addresses or IP address segments can be configured.
  --name
    required    string    body    IP address group name
  --description
    optional    string    body    Remarks of the IP address group. The value contains a maximum of 512 characters.
```

## Examples

```bash
hcloud EdgeSec CreateHttpIpGroup --cli-profile=profileName --ips=value --name=value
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
