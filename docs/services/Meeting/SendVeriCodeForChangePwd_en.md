# SendVeriCodeForChangePwd

This API is used to send a verification code. A user requests to obtain a verification code after passing the verification of the puzzle piece CAPTCHA on the GUI. After receiving a request, the server sends a verification code to the email address or mobile number.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/acs/verifycode/send`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user
    required    string    body    User identity information (mobile number, email address, or user account).The value must be the same as the user identity information contained in the request for sending the puzzle piece CAPTCHA.
    maxLength：255
    minLength：1
  --sendMethod
    optional    string    body    Mode for sending the verification code.This parameter is mandatory when the user type is a real user account. The default value is sms.
    * sms：SMS mode.
    * email：email mode.
  --token
    optional    string    body    Token returned after [[the puzzle piece CAPTCHA is verified](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0101.html)].
```

## Examples

```bash
hcloud Meeting SendVeriCodeForChangePwd --cli-profile=profileName --user=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  expire
    integer    Validity period, in seconds.
  bindPhone
    string    If a verification code is sent to a mobile number, set this parameter to the mobile number bound to the user. (The mobile number is processed to mask some middle characters, for example, +8618****12345.)
  bindEmail
    string    If the verification code is sent to an email address, set this parameter to the email address bound to the user. (The email address is processed to mask some middle characters, for example, tes****ount@huawei.com.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bindEmail": null,
  "bindPhone": "+8618157****1327",
  "expire": 180
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
