# ShowDataMaskStrategyUserAuth

This API is used to obtain data mask strategy permission.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/data-mask-strategy/user-authorization/{{strategy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --strategy_id
    required    string    path    Unique ID of a data mask strategy.
```

## Examples

```bash
hcloud DLI ShowDataMaskStrategyUserAuth --cli-profile=profileName --project_id=value --strategy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  strategy_id
    string    Data mask strategy ID
  users
    array    User information.
  users.user_id
    string    User ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "strategy_id": "string",
  "users": [
    {
      "user_id": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
