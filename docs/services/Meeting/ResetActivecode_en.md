# ResetActivecode

This API is used by an enterprise administrator to reset a hard terminal activation code. The new activation code can be used to activate the hard terminal. This API can be called five times for each hard terminal every 24 hours.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/device/{{sn}}/activecode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --sn
    required    string    path    Terminal SN. The value can contain only numbers, letters, and underscores (_).
    maxLength：30
    minLength：1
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ResetActivecode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ResetActivecode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "country": "chinaPR",
    "emailAddr": "email@huawei.com",
    "smsNumber": "+86173****9092"
  },
  "path": {
    "sn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ResetActivecode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201050010",
  "error_msg": "The number of device activation code reset times in a day has reached the maximum (5).",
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
