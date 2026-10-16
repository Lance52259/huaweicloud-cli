# CheckSlideVerifyCode

This API is used to verify a puzzle piece CAPTCHA. The server receives the request and returns the verification result. Users fit the puzzle piece on the GUI, and then the server verifies the puzzle piece CAPTCHA.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/auth/slideverifycode/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clientType
    required    integer    body    Type of the login client.
    * 0：web client.
    * 5: PC client.
    * 6: mobile app.
    * 16: WeLink PC client.
    * 18: WeLink mobile app.
  --pointX
    required    integer    body    X coordinate of the puzzle piece.
  --slideTime
    required    integer    body    Time used to fit the puzzle piece, in milliseconds.
  --token
    required    string    body    Token returned after [[ the puzzle piece CAPTCHA is sent](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0100.html)].
    maxLength：255
    minLength：1
  --user
    required    string    body    The value must be the same as the user identity information contained in the request for sending the puzzle piece CAPTCHA.
    maxLength：255
    minLength：1
  --checkType
    optional    integer    body    Verification type.
    * 0: login.
    * 1: password retrieval.
    Default value: 0.
```

## Examples

1. Run `hcloud Meeting CheckSlideVerifyCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CheckSlideVerifyCode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "checkType": 1,
    "clientType": 1,
    "pointX": 1,
    "slideTime": 1,
    "token": "value",
    "user": "value"
  }
}
```

```bash
hcloud Meeting CheckSlideVerifyCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  token
    string    Access token, a string.
  expire
    integer    Access token, a string.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "expire": 60,
  "token": "SsKBkZnH9waKRVXj4bjDwfgHWUl1C1Sez"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
