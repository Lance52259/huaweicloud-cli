# CreatePortalRefNonce

This API is used to obtain a nonce for redirecting to Huawei Cloud Meeting Management Platform from the token generation page without login. After the nonce is obtained, you can redirect to the Management Platform via the link https://bmeeting.huaweicloud.com/?lang=en-US&nonce=xxxxxxxxxxxxx#/login.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/acs/auth/portal-ref-nonce`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting CreatePortalRefNonce --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nonce
    string    Nonce used for login redirection. A nonce can be used only once.
    > You can redirect to the Management Platform via the link https://bmeeting.huaweicloud.com/?lang=en-US&nonce=xxxxxxxxxxxxx#/login.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nonce": "1605234442390rBGFA7f9bNnq25GCVlrhHoJAHma2TVls5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
