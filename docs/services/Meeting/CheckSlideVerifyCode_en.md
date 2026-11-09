# CheckSlideVerifyCode

This API is used to verify a puzzle piece CAPTCHA. The server receives the request and returns the verification result. Users fit the puzzle piece on the GUI, and then the server verifies the puzzle piece CAPTCHA.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/auth/slideverifycode/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting CheckSlideVerifyCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CheckSlideVerifyCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "checkType": 1,
    "clientType": 5,
    "pointX": 203,
    "slideTime": 2000,
    "token": "4aOVWuEenIoLAps5PRwjtkFkFuxCnOf5C",
    "user": "a5a04580p6ph5b3d0d7i1"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting CheckSlideVerifyCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
