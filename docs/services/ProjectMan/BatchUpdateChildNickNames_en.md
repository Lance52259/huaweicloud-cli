# BatchUpdateChildNickNames

A user with the te_admin role can update the nicknames of other users.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `PUT /v4/domain/child-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --users.[N].nick_name
    required    string    body    Nickname of the user.
  --users.[N].user_id
    required    string    body    User ID
```

## Examples

```bash
hcloud ProjectMan BatchUpdateChildNickNames --cli-profile=profileName --users.[N].nick_name=value --users.[N].user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
