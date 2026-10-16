# CheckUserInGroup

This API is used to query whether a user belongs to a user group.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `HEAD /v3/groups/{{group_id}}/users/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID
  --user_id
    required    string    path    User ID
```

## Examples

```bash
hcloud ManageOneSCHCS CheckUserInGroup --cli-profile=profileName --group_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
