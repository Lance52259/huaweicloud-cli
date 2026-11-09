# CreateVisionActiveCode

This API is used by an enterprise administrator to generate an activation code for smart TVs, whiteboards, and IdeaHubs.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/vision/activecode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --devName
    required    string    body    Terminal name.
  --devType
    required    string    body    Terminal type.
    * idea-hub: IdeaHub.
    * huawei-vision: smart TV.
    * welink-desktop(iwb): whiteboard.
    * smart-rooms: SmartRooms.
  --country
    optional    string    body    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  --deptCode
    optional    string    body    Department ID. If this parameter is not carried, the root department is used by default.
  --description
    optional    string    body    Remarks.
  --emailAddr
    optional    string    body    Email address.
    > If no Chinese mainland mobile number is passed, the email address is mandatory.
  --smsNumber
    optional    string    body    Number information. If the value is a mobile number, the country/region code must be specified. Only mobile numbers in the Chinese mainland are supported.
    For example, if a mobile number is +86xxxxxxx in the Chinese mainland, the country parameter is mandatory. The mobile number must be in the format of (^$|^[+]?[0-9]+$).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting CreateVisionActiveCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CreateVisionActiveCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "country": "string",
    "deptCode": "string",
    "description": "string",
    "devName": "string",
    "devType": "string",
    "emailAddr": "string",
    "smsNumber": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting CreateVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
