# SearchQosParticipantDetail

* This API is used to query the QoS data of a specific participant in an enterprise by audio, video, screen sharing, and CPU. The measurement period is 5 seconds.
* Permission role = Premium/Standard edition enterprise + Administrator

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/metrics/conference/participant/qos`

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
  --participantID
    required    string    query    Participant ID. The value contains up to 64 bytes.
  --qosType
    required    string    query    QoS type.
    * audio
    * video
    * screen: screen sharing.
    * cpu
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchQosParticipantDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchQosParticipantDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "confType": "value",
    "confUUID": "value",
    "participantID": "value",
    "qosType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchQosParticipantDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user.confUUID
    string    Meeting UUID.
  user.conferenceID
    string    Meeting ID.
  user.participantID
    string    Participant ID.
  user.userUUID
    string    User UUID.
  user.displayName
    string    Participant name or alias.
  user.deptName
    string    Department name.
  user.terminalType
    string    Terminal type.
    * PC: PC.
    * MOBILE: mobile phone.
    * PAD: tablet.
    * MAC: MacBook.
    * WEB: web, for example, using WebRTC to join the meeting.
    * ROOM: meeting room.
    * Hardware terminal: The specific hard terminal type, such as TE50, HUAWEI IDEAHUB, or CISCO, is displayed.
    * OTHER: other devices.
  user.role
    string    Participant role.
    * host
    * guest
    * audience
  user.ipAddress
    string    IP address of the participant.
  user.country
    string    Country/Region.
  user.province
    string    Province (only in China).
  user.city
    string    City (only in China).
  user.appVersion
    string    Version of the Huawei Cloud Meeting app.
  user.joinTime
    integer    Time when the participant joins the meeting (UTC time). The value is a Unix timestamp, in milliseconds.
  user.leftTime
    integer    Time when the participant leaves the meeting (UTC time). The value is a Unix timestamp, in milliseconds.
    > * If the participant is in the meeting, the value of leftTime is 0.
    > * If the participant has left the meeting, the value of leftTime is the time when the participant leaves the meeting.
  user.systemInfo
    string    System information.
  user.networkType
    string    Network type.
  user.alarm
    string    Overall alarm. Values: YES and NO.
    > * If an alarm is generated for audio (Tx/Rx), video (Tx/Rx), screen sharing (Tx/Rx), or CPU, the overall alarm status is YES.
  user.audioAlarmSend
    string    Audio Tx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of sending audio reaches the alarm threshold, the audio Tx alarm status is YES.
  user.videoAlarmSend
    string    Video Tx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of sending video reaches the alarm threshold, the video Tx alarm status is YES.
  user.screenAlarmSend
    string    Screen sharing Tx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of sending screen sharing reaches the alarm threshold, the screen sharing Tx alarm status is YES.
  user.audioAlarmRec
    string    Audio Rx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of receiving audio reaches the alarm threshold, the audio Rx alarm status is YES.
  user.videoAlarmRec
    string    Video Rx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of receiving video reaches the alarm threshold, the video Rx alarm status is YES.
  user.screenAlarmRec
    string    Screen sharing Rx alarm. The options are Yes and No.
    > * If the jitter, delay, or packet loss rate of receiving screen sharing reaches the alarm threshold, the screen sharing Rx alarm status is YES.
  user.cpuAlarm
    string    CPU alarm. The options are Yes and No.
    > * If an alarm is generated for the maximum CPU usage of the app or system on the device side, the CPU alarm status is YES.
  user.microphoneInfo
    string    Microphone.
  user.speakerInfo
    string    Speaker.
  user.cameraInfo
    string    Camera.
  user.dataCenter
    string    Data center.
  user.leftReason
    integer    Reason for leaving the meeting. This parameter is used only for identifying the reason for leaving the meeting and is not used to determine whether the participant has left the meeting. The initial value of this parameter for online participants is 0.
    > * 0: The participant leaves the meeting normally.
    > * 1: The participant leaves the meeting due to a network exception.
  user.existQos
    boolean    Whether QoS data of the participant exists.
    true: QoS data exists.
    false: QoS data does not exist.
  qos.type
    string    QoS type.
    * audio
    * video
    * screen: screen sharing.
    * cpu
  qos.send.bitrate.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.send.bitrate.[N].value
    string    QoS value.
  qos.send.latency.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.send.latency.[N].value
    integer    QoS value.
  qos.send.latency.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.send.latency.[N].threshold
    integer    Threshold at the time point.
  qos.send.jitter.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.send.jitter.[N].value
    integer    QoS value.
  qos.send.jitter.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.send.jitter.[N].threshold
    integer    Threshold at the time point.
  qos.send.packet_loss_max.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.send.packet_loss_max.[N].value
    integer    QoS value.
  qos.send.packet_loss_max.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.send.packet_loss_max.[N].threshold
    integer    Threshold at the time point.
  qos.send.resolution.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.send.resolution.[N].value
    string    QoS value.
  qos.send.frame.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.send.frame.[N].value
    string    QoS value.
  qos.receive.bitrate.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.receive.bitrate.[N].value
    string    QoS value.
  qos.receive.latency.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.receive.latency.[N].value
    integer    QoS value.
  qos.receive.latency.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.receive.latency.[N].threshold
    integer    Threshold at the time point.
  qos.receive.jitter.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.receive.jitter.[N].value
    integer    QoS value.
  qos.receive.jitter.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.receive.jitter.[N].threshold
    integer    Threshold at the time point.
  qos.receive.packet_loss_max.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.receive.packet_loss_max.[N].value
    integer    QoS value.
  qos.receive.packet_loss_max.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.receive.packet_loss_max.[N].threshold
    integer    Threshold at the time point.
  qos.receive.resolution.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.receive.resolution.[N].value
    string    QoS value.
  qos.receive.frame.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.receive.frame.[N].value
    string    QoS value.
  qos.cpu.client_cpu_max.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.cpu.client_cpu_max.[N].value
    integer    QoS value.
  qos.cpu.client_cpu_max.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.cpu.client_cpu_max.[N].threshold
    integer    Threshold at the time point.
  qos.cpu.system_cpu_max.[N].time
    string    QoS time point (UTC time). Format: yyyy-MM-ddTHH:mm:ss.SSSZ.
  qos.cpu.system_cpu_max.[N].value
    integer    QoS value.
  qos.cpu.system_cpu_max.[N].alarm
    boolean    Whether a threshold alarm is generated at the time point.
    * true: yes.
    * false: no.
  qos.cpu.system_cpu_max.[N].threshold
    integer    Threshold at the time point.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "qos": {
    "receive": {
      "bitrate": [
        {
          "time": "2021-04-16T06:15:27.059Z",
          "value": "29.0"
        },
        {
          "time": "2021-04-16T06:16:19.991Z",
          "value": "29.0"
        }
      ],
      "frame": [
        {
          "time": "2021-04-16T06:15:27.059Z",
          "value": "2.0"
        },
        {
          "time": "2021-04-16T06:16:19.991Z",
          "value": "2.0"
        }
      ],
      "jitter": [
        {
          "alarm": false,
          "threshold": 200,
          "time": "2021-04-16T06:15:27.059Z",
          "value": 5
        },
        {
          "alarm": true,
          "threshold": 200,
          "time": "2021-04-16T06:16:19.991Z",
          "value": 205
        }
      ],
      "latency": [
        {
          "alarm": false,
          "threshold": 1000,
          "time": "2021-04-16T06:15:27.059Z",
          "value": 38
        },
        {
          "alarm": false,
          "threshold": 1000,
          "time": "2021-04-16T06:16:19.991Z",
          "value": 41
        }
      ],
      "packet_loss_max": [
        {
          "alarm": false,
          "threshold": 30,
          "time": "2021-04-16T06:15:27.059Z",
          "value": 0
        },
        {
          "alarm": false,
          "threshold": 30,
          "time": "2021-04-16T06:16:19.991Z",
          "value": 0
        }
      ],
      "resolution": [
        {
          "time": "2021-04-16T06:15:27.059Z",
          "value": "1920*1080"
        },
        {
          "time": "2021-04-16T06:16:19.991Z",
          "value": "1920*1080"
        }
      ]
    },
    "send": {
      "bitrate": [
        {
          "time": "2021-04-16T06:15:32.346Z",
          "value": "29.0"
        },
        {
          "time": "2021-04-16T06:15:37.640Z",
          "value": "29.0"
        }
      ],
      "frame": [
        {
          "time": "2021-04-16T06:15:27.059Z",
          "value": "2.0"
        },
        {
          "time": "2021-04-16T06:16:19.991Z",
          "value": "2.0"
        }
      ],
      "jitter": [
        {
          "alarm": false,
          "threshold": 200,
          "time": "2021-04-16T06:15:32.346Z",
          "value": 0
        },
        {
          "alarm": false,
          "threshold": 200,
          "time": "2021-04-16T06:15:37.640Z",
          "value": 0
        }
      ],
      "latency": [
        {
          "alarm": false,
          "threshold": 1000,
          "time": "2021-04-16T06:15:32.346Z",
          "value": 37
        },
        {
          "alarm": true,
          "threshold": 1000,
          "time": "2021-04-16T06:15:37.640Z",
          "value": 1100
        }
      ],
      "packet_loss_max": [
        {
          "alarm": false,
          "threshold": 30,
          "time": "2021-04-16T06:15:32.346Z",
          "value": 0
        },
        {
          "alarm": false,
          "threshold": 30,
          "time": "2021-04-16T06:15:37.640Z",
          "value": 4
        }
      ],
      "resolution": [
        {
          "time": "2021-04-16T06:15:27.059Z",
          "value": "128*96"
        },
        {
          "time": "2021-04-16T06:16:19.991Z",
          "value": "128*96"
        }
      ]
    },
    "type": "video"
  },
  "user": {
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
    "ipAddress": "xxx.xxx.xxx.xxx",
    "joinTime": 1618221040984,
    "leftReason": 0,
    "leftTime": 1618221294256,
    "microphoneInfo": "Microphone (2- High Definition Audio Device)",
    "networkType": "wired ethernet",
    "participantID": "a9625nh0n0nin090h0vvgjk99gvh2gqg",
    "province": "Zhejiang Province",
    "role": "host",
    "screenAlarmRec": "NO",
    "screenAlarmSend": "NO",
    "speakerInfo": "Realtek HD Audio 2nd output (Realtek(R) Audio)",
    "systemInfo": "win32-10.0.18363",
    "terminalType": "PC",
    "userUUID": "43148a731606489fa3144ff2e3e2a567",
    "videoAlarmRec": "NO",
    "videoAlarmSend": "NO"
  }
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
