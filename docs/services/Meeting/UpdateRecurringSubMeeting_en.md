# UpdateRecurringSubMeeting

This API is used to edit an upcoming recurring meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/management/conferences/cyclesubconf`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    Whether the request is sent from a third-party portal.
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --conferenceID
    required    string    query    Meeting ID.
  --userUUID
    optional    string    query    UUID of the user (registered on the USG).
  --cycleSubConfID
    required    string    body    Meeting ID.
  --length
    required    integer    body    Meeting duration, in minutes. Value range: 15 to 1440.
  --mediaTypes
    required    string    body    Media type of the meeting.
    The value consists of one or multiple enumerated values, which are separated by commas (,). The enumerated values are as follows:
    * Voice: voice.
    * Video: SD video.
    * HDVideo: HD video (This enumerated value and Video are mutually exclusive. If both values are specified, the system uses Video.)
    * Telepresence: telepresence (This enumerated value is mutually exclusive with HDVideo and Video. If all the three values are specified, the system uses Telepresence.) This value is reserved.
    * Data: multimedia (This enumerated value is determined by the system configuration.)
  --startTime
    required    string    body    UTC time when the meeting starts.
    Format: yyyy-MM-dd HH:mm.
    > * If you do not specify this parameter when scheduling a meeting, the meeting will start immediately.
    > * The time is the UTC±00:00 time.
  --confConfigInfo.allowGuestStartConf
    optional    boolean    body    Whether to allow guests to start the meeting. (This parameter is valid only for meetings with random IDs.)
    * true: Guests can start the meeting.
    * false: Guests cannot start the meeting.
  --confConfigInfo.audienceCallInRestriction
    optional    integer    body    Participants who can join the webinar.
    * 0: everyone.
    * 2: enterprise users and invited users.
  --confConfigInfo.callInRestriction
    optional    integer    body    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  --confConfigInfo.enableWaitingRoom
    optional    boolean    body    Whether the waiting room is enabled.
  --confConfigInfo.showAudienceCountInfo.baseAudienceCount
    optional    integer    body    Attendee quantity base, ranging from 0 to 10,000.
  --confConfigInfo.showAudienceCountInfo.multiple
    optional    number    body    Multiplier, ranging from 1 to 10. The value can be accurate to one decimal place.
  --confConfigInfo.showAudienceCountInfo.showAudienceMode
    optional    integer    body    Rule of displaying the number of attendees. The server calculates and delivers the number of attendees to clients.
    * 0: Do not display the number of participants.
    * 1: Multiply the number (N) of online or online and offline attendees. You can configure a multiplier X and attendee quantity base Y. Displayed number of attendees = N x X + Y. X can be accurate to one decimal place. If the value of N x X is not an integer, round it down. X ranges from 1 to 10, and Y ranges from 0 to 10,000.
  --description
    optional    string    body    Meeting description, which contains up to 200 characters.
  --isAutoRecord
    optional    integer    body    Whether to automatically start recording for the meeting. This parameter is valid only when recordType is set to 2 or 3. Default value: 0.
    * 1: The recording is automatically started.
    * 0: The recording is not automatically started.
  --recordAuthType
    optional    integer    body    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateRecurringSubMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateRecurringSubMeeting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "confConfigInfo": {
      "allowGuestStartConf": true,
      "audienceCallInRestriction": 0,
      "callInRestriction": 0,
      "enableWaitingRoom": true,
      "showAudienceCountInfo": {
        "baseAudienceCount": 0,
        "multiple": 0,
        "showAudienceMode": 0
      }
    },
    "cycleSubConfID": "string",
    "description": "string",
    "isAutoRecord": 0,
    "length": 0,
    "mediaTypes": "string",
    "recordAuthType": 0,
    "startTime": "string"
  },
  "query": {
    "conferenceID": "value",
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateRecurringSubMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 401)

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
