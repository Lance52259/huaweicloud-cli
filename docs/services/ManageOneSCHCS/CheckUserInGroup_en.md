# CheckUserInGroup

This API is used to query whether a user belongs to a user group.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `HEAD /v3/groups/{{group_id}}/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
