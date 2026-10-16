# UpdatePwd

This API is used by an enterprise user to change the password. When the server receives a request, it changes the password and returns the result.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    body    Account, which must contain the domain name.
    maxLength: 255
    minLength: 1
  --newPwd
    required    string    body    New login password.
    Password requirements:
    * The password contains 8 to 32 characters.
    * The password must contain at least two of the following: lowercase letters, uppercase letters, numbers, and special characters (`~!@#$%^&*()-_=+\|[{}];:",'<.>/?).
    * The new password must be different from the old password.
    * The password cannot be updated within five minutes after the last password change.
    * The new password cannot be the same as passwords used recently.
    * The password cannot contain three or more of the same characters consecutively.
    * The password cannot be the same as the name or the reverse of the name (case insensitive).The new password and old password must contain at least two different characters.
  --oldPwd
    required    string    body    Old login password.
    maxLength: 255
    minLength: 1
```

## Examples

1. Run `hcloud Meeting UpdatePwd --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdatePwd --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account": "value",
    "newPwd": "value",
    "oldPwd": "value"
  }
}
```

```bash
hcloud Meeting UpdatePwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
