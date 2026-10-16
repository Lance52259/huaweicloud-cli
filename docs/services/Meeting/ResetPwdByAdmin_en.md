# ResetPwdByAdmin

This API is used by an enterprise administrator to reset the password for an enterprise user. When receiving a password resetting request, the server resets the password, sends the new password to the email address or mobile number of the enterprise user, and returns the result.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/password/admin/reset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    body    Account of the user whose password will be changed.
    maxLength：255
    minLength：1
```

## Examples

```bash
hcloud Meeting ResetPwdByAdmin --cli-profile=profileName --X-Access-Token=value --account=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
