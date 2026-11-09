# SendVeriCodeForUpdateUserInfo

This API is used by an enterprise user to obtain a verification code for changing the mobile number or email address. After this API is called, the system sends the verification code to the user's mobile number or email address. The verification code is valid within one minute.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/member/verification-code`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --contact
    required    string    body    Mobile number or email address of the user. The backend automatically identifies whether it is a mobile number or an email address.
    If the value is a mobile number, the mobile number must contain the country or region code. For example, a mobile number in Chinese mainland is +86xxxxxxxxxxxxxxx. This parameter is combined with the country parameter.
    maxLength：255
    minLength：1
  --country
    optional    string    body    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  --verificationCode
    optional    string    body    Verification code, which must be carried in the verification scenario.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SendVeriCodeForUpdateUserInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SendVeriCodeForUpdateUserInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contact": "+86123456789",
    "country": "chinaPR",
    "verificationCode": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SendVeriCodeForUpdateUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000003",
  "error_msg": "Invalid parameter",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
