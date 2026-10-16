# ResetVisionActiveCode

This API is used by an enterprise administrator to reset an activation code. After the resetting, the original device is unbound and must be activated again. If the mobile number or email address is not specified, the new activation code will not be sent.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/corp/vision/activecode/{{account}}/reset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    path    Account.
    Use the value of userAccount in the response to the request for [[Querying Users in Pages](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0071.html)].
  --country
    optional    string    body    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  --emailAddr
    optional    string    body    Email address.
    maxLength：255
    minLength：0
  --smsNumber
    optional    string    body    Number information. If the value is a mobile number, the country/region code must be specified.For example, if a mobile number is +86xxxxxxx in the Chinese mainland, the country parameter is mandatory. The mobile number must be in the format of (^$|^[+]?[0-9]+$).
    maxLength：32
    minLength：0
```

## Examples

1. Run `hcloud Meeting ResetVisionActiveCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ResetVisionActiveCode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "country": "value",
    "emailAddr": "value",
    "smsNumber": "value"
  },
  "path": {
    "account": "value"
  }
}
```

```bash
hcloud Meeting ResetVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  activeCode
    string    Activation code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
