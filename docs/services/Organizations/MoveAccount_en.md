# MoveAccount

This API is used to move an account from its current source location (root or OU) to the specified destination location (root or OU).

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/accounts/{{account_id}}/move`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_id
    required    string    path    Unique ID of an account.
  --destination_parent_id
    required    string    body    Unique ID of the root or OU which you want to move the account to.
  --source_parent_id
    required    string    body    Unique ID of the root or OU which you want to move the account from.
```

## Examples

```bash
hcloud Organizations MoveAccount --cli-profile=profileName --account_id=value --destination_parent_id=value --source_parent_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
