# SetCustomMultiPicture

This API is used to customize continuous presence in a meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/display/customMultiPicture`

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
    required    integer    body    Whether to manually customize continuous presence.
    * 0: no.
    * 1: yes.
  --imageType
    optional    string    body    Layout type. This parameter is valid when you manually configure continuous presence. For details about the mapping between imageType values and layouts,  see Figure imageType (layout type)
  --multiPicSaveOnly
    optional    boolean    body    Whether to save continuous presence only.
    * true: Save continuous presence only.
    * false: Save and apply continuous presence.
    > - Saving continuous presence only will not broadcast continuous presence.
    > - Saving and applying continuous presence:
    > * When the meeting status is broadcasting continuous presence, voice-activated single screen, voice-activated continuous presence, or displaying continuous presence to the host, saving and applying continuous presence will change the screen layout without changing the meeting status.
    > * When a meeting is in other statuses, for example, automatic continuous presence, broadcasting a participant, or giving the floor to a participant, saving and applying continuous presence will change the meeting status to broadcasting continuous presence.During broadcasting continuous presence, voice-activated continuous presence, or voice activated single screen, you cannot display continuous presence to the host.
  --picLayoutInfo.subPicLayoutInfoList.[N].id
    optional    integer    body    Screen index.
  --picLayoutInfo.subPicLayoutInfoList.[N].left
    optional    integer    body    Screen index from left to right.
  --picLayoutInfo.subPicLayoutInfoList.[N].top
    optional    integer    body    Screen index from top to bottom.
  --picLayoutInfo.subPicLayoutInfoList.[N].xSize
    optional    integer    body    Horizontal size of the screen.
  --picLayoutInfo.subPicLayoutInfoList.[N].ySize
    optional    integer    body    Vertical size of the screen.
  --picLayoutInfo.x
    optional    integer    body    Number of horizontal screens.
  --picLayoutInfo.y
    optional    integer    body    Number of vertical screens.
  --subscriberInPics.[N].index
    optional    integer    body    Sequence number of each screen in continuous presence. The sequence number starts from 1.
    Default value: 1.
  --subscriberInPics.[N].isAssistStream
    optional    integer    body    Whether a stream is a presentation. Default value: 0.
    * 0: no.
    * 1: yes.
  --subscriberInPics.[N].subscriber.[N]
    optional    array<string>    body    Participant ID list in the screen. The value can be the SIP number or SIP number#Terminal type. The SIP number is obtained by calling the API for querying meeting details in real time.
  --switchTime
    optional    integer    body    Interval of displaying participants. Value range: 10 to 120. The default value is 10. Unit: second.
    This parameter is valid only for multi-screen layouts.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SetCustomMultiPicture --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetCustomMultiPicture --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "imageType": "string",
    "manualSet": 0,
    "multiPicSaveOnly": true,
    "picLayoutInfo": {
      "subPicLayoutInfoList": [
        {
          "id": 0,
          "left": 0,
          "top": 0,
          "xSize": 0,
          "ySize": 0
        }
      ],
      "x": 0,
      "y": 0
    },
    "subscriberInPics": [
      {
        "index": 0,
        "isAssistStream": 0,
        "subscriber": [
          {}
        ]
      }
    ],
    "switchTime": 0
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SetCustomMultiPicture --cli-profile=profileName --cli-jsonInput=request.json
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
