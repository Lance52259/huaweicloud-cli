# SetMultiPicture

This API is used to set continuous presence. This API is deprecated. Use the API for [[customizing continuous presence](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0418.html)].


- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/display/multiPicture`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --manualSet
    required    integer    body    Whether to customize continuous presence.
    * 0: no.
    * 1: yes.
  --imageType
    optional    string    body    Number of screens. This parameter is valid when manualSet is set to 1.
    * Single: single screen.
    * Two: two screens.
    * Three: three screens.
    * Four: four screens.
    * Six: six screens.
    * Nine: nine screens.
    * Sixteen: 16 screens.
  --subscriberInPics.[N].index
    optional    integer    body    Sequence number of each screen in continuous presence. The sequence number starts from 1.
    Default value: 1.
  --subscriberInPics.[N].isAssistStream
    optional    integer    body    Whether a stream is a presentation. Default value: 0.
    * 0: no.
    * 1: yes.
  --subscriberInPics.[N].subscriber.[N]
    optional    array<string>    body    Participant ID list in each screen. Set this parameter to the value of pid obtained through the API for querying real-time meeting details.
  --switchTime
    optional    integer    body    Interval of displaying participants. Value range: 10 to 120. The default value is 10. Unit: second.
    This parameter is valid only for multi-screen layouts.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SetMultiPicture --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetMultiPicture --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "imageType": "value",
    "manualSet": 1,
    "subscriberInPics": [
      {
        "index": 1,
        "isAssistStream": 1,
        "subscriber": [
          {}
        ]
      }
    ],
    "switchTime": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SetMultiPicture --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
