# ShowRealTimeInfoOfMeeting

This API is used to query meeting details in real time.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/control/conferences/realTimeInfo`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
```

## Examples

```bash
hcloud Meeting ShowRealTimeInfoOfMeeting --cli-profile=profileName --X-Conference-Authorization=value --conferenceID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attendees.[N].accountID
    string    Participant account.
  attendees.[N].userUUID
    string    Participant UUID.
  attendees.[N].name
    string    Participant name or alias. The value can contain up to 96 characters.
  attendees.[N].phone
    string    Registration number of the participant's device. (The SIP and tel number formats are supported.) The value can contain up to 127 characters.
    Number of the middle screen when the device is a triple-screen telepresence device.
  attendees.[N].phoneLeft
    string    Number of the left screen when the device is a triple-screen telepresence device. This field is reserved.
  attendees.[N].phoneRight
    string    Number of the right screen when the device is a triple-screen telepresence device. This field is reserved.
  participants.[N].pid
    string    Participant ID.
  participants.[N].name
    string    Participant name or alias. The value can contain up to 96 characters.
  participants.[N].phone
    string    Registration number of the participant's device. (The SIP and tel number formats are supported.) The value can contain up to 127 characters.
  participants.[N].state
    integer    User status. Participants who have not joined the meeting or have left the meeting are not displayed in the online participant list.
    * 0: The participant is in the meeting.
    * 1: The participant is being called.
    * 2: The participant is joining the meeting.
  participants.[N].video
    integer    Audio or video.
    * 0: audio.
    * 1: video.
  participants.[N].mute
    integer    Microphone status.
    * 0: enabled.
    * 1: disabled.
  participants.[N].hand
    integer    Hand raising status of a participant.
    * 0: The participant is not raising hands.
    * 1: The participant is raising hands.
  confInfo.chairID
    string    Host ID.
  confInfo.coHosts.[N]
    array<string>    CoHost ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attendees": [
    {
      "name": "Beijing Site",
      "phone": "+991116006766",
      "userUUID": "ff80808167ef1edf0167f339533d05a6"
    }
  ],
  "confInfo": {
    "chairID": "19ec603353bc11eab6b7a71f8c3e47c3"
  },
  "participants": [
    {
      "hand": 0,
      "mute": 0,
      "name": "Beijing Site",
      "phone": "+991116006766",
      "pid": "19ec603353bc11eab6b7a71f8c3e47c3",
      "state": 0,
      "video": 1
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
