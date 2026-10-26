# DeregisterDelegatedAdministrator

This API is used to remove the specified member account as the delegated administrator for the specified service. It can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/delegated-administrators/deregister`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_id
    required    string    body    Unique ID of an account.
  --service_principal
    required    string    body    Name of the service principal.
```

## Examples

```bash
hcloud Organizations DeregisterDelegatedAdministrator --cli-profile=profileName --account_id=value --service_principal=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
