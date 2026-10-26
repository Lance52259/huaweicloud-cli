# SearchQosParticipants

* This API is used to query QoS of participants in a meeting under an enterprise.
* Permission role = Premium/Standard edition enterprise + Administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/metrics/conference/participants`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --confType
    required    string    query    Meeting type.
    * online: ongoing meeting.
    * history: historical meeting.
  --confUUID
    required    string    query    Meeting UUID.
  --limit
    optional    integer    query    Number of records to be queried.
    * Value range: 1 to 500. The default value is 20.
  --offset
    optional    integer    query    Query offset.
    * The value is greater than or equal to 0.
    * If the value is greater than or equal to the maximum number of records, the data on the last page is returned.
    The default value is 0.
  --searchKey
    optional    string    query    The meeting topic, scheduler, and meeting ID can be used as keywords for fuzzy match. The value contains up to 512 bytes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchQosParticipants --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchQosParticipants --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "confType": "value",
    "confUUID": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchQosParticipants --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records.
  limit
    integer    Number of queried records.
  offset
    integer    Query offset.
  data.[N].confUUID
    string    Meeting UUID.
  data.[N].conferenceID
    string    Meeting ID.
  data.[N].participantID
    string    Participant ID.
  data.[N].userUUID
    string    User UUID.
  data.[N].displayName
    string    Participant name or alias.
  data.[N].deptName
    string    Department name.
  data.[N].terminalType
    string    Terminal type.
    * PC: PC.
    * MOBILE: mobile phone.
    * PAD: tablet.
    * MAC: MacBook.
    * WEB: web, for example, using WebRTC to join the meeting.
    * ROOM: meeting room.
    * Hardware terminal: The specific hard terminal type, such as TE50, HUAWEI IDEAHUB, or CISCO, is displayed.
    * OTHER: other devices.
  data.[N].role
    string    Participant role.
    * host
    * guest
    * audience
  data.[N].ipAddress
    string    IP address of the participant.
  data.[N].country
    string    Country/Region.
  data.[N].province
    string    Province (only in China).
  data.[N].city
    string    City (only in China).
  data.[N].appVersion
    string    Version of the Huawei Cloud Meeting app.
  data.[N].joinTime
    integer    Time when the participant joins the meeting (UTC time). The value is a Unix timestamp, in milliseconds.
  data.[N].leftTime
    integer    Time when the participant leaves the meeting (UTC time). The value is a Unix timestamp, in milliseconds.
    > * If the participant is in the meeting, the value of leftTime is 0.
    > * If the participant has left the meeting, the value of leftTime is the time when the participant leaves the meeting.
  data.[N].systemInfo
    string    System information.
  data.[N].networkType
    string    Network type.
  data.[N].alarm
    string    Overall alarm. Values: YES and NO.
    > * If an alarm is generated for audio (Tx/Rx), video (Tx/Rx), screen sharing (Tx/Rx), or CPU, the overall alarm status is YES.
  data.[N].audioAlarmSend
    string    Audio Tx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of sending audio reaches the alarm threshold, the audio Tx alarm status is YES.
  data.[N].videoAlarmSend
    string    Video Tx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of sending video reaches the alarm threshold, the video Tx alarm status is YES.
  data.[N].screenAlarmSend
    string    Screen sharing Tx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of sending screen sharing reaches the alarm threshold, the screen sharing Tx alarm status is YES.
  data.[N].audioAlarmRec
    string    Audio Rx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of receiving audio reaches the alarm threshold, the audio Rx alarm status is YES.
  data.[N].videoAlarmRec
    string    Video Rx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of receiving video reaches the alarm threshold, the video Rx alarm status is YES.
  data.[N].screenAlarmRec
    string    Screen sharing Rx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of receiving screen sharing reaches the alarm threshold, the screen sharing Rx alarm status is YES.
  data.[N].cpuAlarm
    string    CPU alarm. The options are Yes and No.
    > * If an alarm is generated for the maximum CPU usage of the app or system on the device side, the CPU alarm status is YES.
  data.[N].microphoneInfo
    string    Microphone.
  data.[N].speakerInfo
    string    Speaker.
  data.[N].cameraInfo
    string    Camera.
  data.[N].dataCenter
    string    Data center.
  data.[N].leftReason
    integer    Reason for leaving the meeting. This parameter is used only for identifying the reason for leaving the meeting and is not used to determine whether the participant has left the meeting. The initial value of this parameter for online participants is 0.
    > * 0: The participant leaves the meeting normally.
    > * 1: The participant leaves the meeting due to a network exception.
  data.[N].existQos
    boolean    Whether QoS data of the participant exists.
    true: QoS data exists.
    false: QoS data does not exist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "data": [
    {
      "alarm": "YES",
      "appVersion": "60.15.5",
      "audioAlarmRec": "YES",
      "audioAlarmSend": "YES",
      "cameraInfo": "Lenovo EasyCamera",
      "city": "Chengdu",
      "confUUID": "a3d9a31c8af211eb8075a12479434adb",
      "conferenceID": "98909587",
      "country": "China",
      "cpuAlarm": "NO",
      "dataCenter": "Region-China-2",
      "deptName": "R \u0026 D department",
      "displayName": "Shenzhen Branch",
      "existQos": false,
      "ipAddress": "xxx.xxx.xxx.xxx",
      "joinTime": 1618220940926,
      "leftReason": 0,
      "leftTime": 1618221194202,
      "microphoneInfo": "Microphone Array (Realtek(R) Audio)",
      "networkType": "wifi",
      "participantID": "kxxwoo5hmo9khlmggklawbwiwfl999bw",
      "province": "Sichuan Province",
      "role": "host",
      "screenAlarmRec": "NO",
      "screenAlarmSend": "NO",
      "speakerInfo": "Speakers/Headphones (Realtek(R) Audio)",
      "systemInfo": "android-11",
      "terminalType": "PC",
      "userUUID": "ff80808167ef1edf0167f339533d05a6",
      "videoAlarmRec": "YES",
      "videoAlarmSend": "NO"
    },
    {
      "alarm": "NO",
      "appVersion": "7.4.5",
      "audioAlarmRec": "NO",
      "audioAlarmSend": "NO",
      "cameraInfo": "Camera 0, Facing back, Orientation 90",
      "city": "Hangzhou",
      "confUUID": "a3d9a31c8af211eb8075a12479434adb",
      "conferenceID": "98909587",
      "country": "China",
      "cpuAlarm": "NO",
      "dataCenter": "Region-China-2",
      "deptName": "R \u0026 D department",
      "displayName": "Hangzhou Branch",
      "existQos": true,
      "ipAddress": "xxx.xxx.xxx.xxx",
      "joinTime": 1618221040984,
      "leftReason": 0,
      "leftTime": 1618221294256,
      "microphoneInfo": "Microphone (2- High Definition Audio Device)",
      "networkType": "wired ethernet",
      "participantID": "a9625nh0n0nin090h0vvgjk99gvh2gqg",
      "province": "Zhejiang Province",
      "role": "guest",
      "screenAlarmRec": "NO",
      "screenAlarmSend": "NO",
      "speakerInfo": "Realtek HD Audio 2nd output (Realtek(R) Audio)",
      "systemInfo": "win32-10.0.18363",
      "terminalType": "PC",
      "userUUID": "43148a731606489fa3144ff2e3e2a567",
      "videoAlarmRec": "NO",
      "videoAlarmSend": "NO"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
