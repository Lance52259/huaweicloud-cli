# StartDeviceAuthorization

This API is used to request device authorization.

- Service: IdentityCenterOIDC (IdentityCenterOIDC)
- API Version: v1
- Request: `POST /v1/device/authorize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  device_code
    string    Device code used by the device to poll session tokens
  expires_in
    integer    Expiration time of a device code (in seconds)
  interval
    integer    Number of seconds the client must wait for between two attempts when polling a session
  user_code
    string    One-time user verification code. This operation is required when authorizing a device in use.
  verification_uri
    string    URI of the validation page for authorizing a device using the one-time user verification code
  verification_uri_complete
    string    Alternate URL that the client can use to automatically start the browser. This procedure skips the manual steps of the user accessing the validation page and entering the code.
```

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
