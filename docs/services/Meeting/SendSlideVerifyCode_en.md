# SendSlideVerifyCode

This API is used to send a puzzle piece CAPTCHA. After receiving the request, the server returns the puzzle piece and original piece, which will be displayed on the frontend GUI. The enterprise user must fit the puzzle piece.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/acs/auth/slideverifycode/send`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clientType
    required    integer    body    Type of the login client.
    * 0: web client.
    * 5: PC client.
    * 6: mobile app.
  --user
    required    string    body    User identity information (mobile number, email address, or user account).
    maxLength：255
    minLength：1
  --checkType
    optional    integer    body    Verification type.
    * 0: login.
    * 1: password retrieval.
    Default value: 0.
```

## Examples

```bash
hcloud Meeting SendSlideVerifyCode --cli-profile=profileName --clientType=1 --user=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  shadowImage
    string    Original image, which is defined using data:url.
  cutImage
    string    Puzzle piece.
  pointY
    integer    Y coordinate of the puzzle piece.
  token
    string    Token of the verification code, a string.
  expire
    integer    Validity period of the CAPTCHA, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cutImage": "data:image/png;base64,...",
  "expire": 60,
  "pointY": 28,
  "shadowImage": "data:image/png;base64,...",
  "token": "8gzNGRyCbe1Qu7T2YJfRtjHDdhAZdQIN7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
