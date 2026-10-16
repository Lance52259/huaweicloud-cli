# StartDeviceAuthorization

This API is used to request device authorization.

- Service: IdentityCenterOIDC (IdentityCenterOIDC)
- API Version: v1
- Request: `POST /v1/device/authorize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --client_id
    required    string    body    Unique ID of the client registered in the IAM Identity Center
  --client_secret
    required    string    body    Secret string generated for the client to obtain authorization from services in subsequent calls
  --start_url
    required    string    body    User Portal URL
```

## Examples

```bash
hcloud IdentityCenterOIDC StartDeviceAuthorization --cli-profile=profileName --client_id=value --client_secret=value --start_url=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "device_code": "1234567890123456789012345678901234567890123456789012345678901234",
  "expires_in": 1684955360,
  "interval": 10,
  "user_code": "1234567890123456",
  "verification_uri": "https://example-erification.example.com/erification/url",
  "verification_uri_complete": "https://example-erification-complete.example.com/erification/url"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
