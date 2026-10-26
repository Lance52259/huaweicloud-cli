# Login

Authenticate the login of a third-party user.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /services/care/login`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-auth-key
    required    string    header    Password of a third-party user.
  --x-auth-user
    required    string    header    Name of a third-party user.
```

## Examples

```bash
hcloud ManageOneOCHCS Login --cli-profile=profileName --x-auth-key=value --x-auth-user=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
