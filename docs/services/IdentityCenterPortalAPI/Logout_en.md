# Logout

This API is used to send an API call request to IAM Identity Center to invalidate the IAM Identity Center login session on the service side.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `POST /v1/logout`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access-token
    required    string    header    Access token issued through the token creation API.
```

## Examples

```bash
hcloud IdentityCenterPortalAPI Logout --cli-profile=profileName --access-token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
