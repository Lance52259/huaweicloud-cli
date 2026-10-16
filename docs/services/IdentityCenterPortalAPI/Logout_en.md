# Logout

This API is used to send an API call request to IAM Identity Center to invalidate the IAM Identity Center login session on the service side.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `POST /v1/logout`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access-token
    required    string    header    Access token issued through the token creation API.
```

## Examples

```bash
hcloud IdentityCenterPortalAPI Logout --cli-profile=profileName --access-token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
