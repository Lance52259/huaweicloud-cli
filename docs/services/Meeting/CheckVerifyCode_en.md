# CheckVerifyCode

This API is used to verify a verification code. After receiving a request, the server returns the result.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/verifycode/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --code
    required    string    body    Verification code.
    maxLength：32
    minLength：1
  --user
    required    string    body    The value must be the same as the user identity information contained in the request for sending the verification code.
    maxLength：255
    minLength：1
```

## Examples

```bash
hcloud Meeting CheckVerifyCode --cli-profile=profileName --code=value --user=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  token
    string    Access token, a string.
  expire
    integer    Validity period, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "expire": 180,
  "token": "Sm7jODx4lZolwX6rxTszRTiEBB7sb8B50"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
