# ShowBuiltInPolicyDefinition

This API is used to query a built-in policy based on the policy ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/policy-definitions/{{policy_definition_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of the information to return.The default value is zh-cn.
  --policy_definition_id
    required    string    path    Specifies the policy ID.
```

## Examples

```bash
hcloud Config ShowBuiltInPolicyDefinition --cli-profile=profileName --policy_definition_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "The EIP resource is non-compliant if it is not bound to any other resources.",
  "id": "5f8d5428ffeecc14f1fb5205",
  "keywords": [
    "ecs"
  ],
  "name": "ecs-instance-no-public-ip",
  "parameters": {},
  "policy_rule": {
    "allOf": [
      {
        "comparator": "equals",
        "pattern": "ecs",
        "value": "${resource().provider}"
      },
      {
        "comparator": "equals",
        "pattern": "cloudservers",
        "value": "${resource().type}"
      },
      {
        "comparator": "greater",
        "pattern": 0,
        "value": "${length(filter(resource().properties.addresses, lambda x: equals(x.OsExtIpsType, 'floating')))}"
      }
    ]
  },
  "policy_rule_type": "dsl",
  "policy_type": "builtin"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
