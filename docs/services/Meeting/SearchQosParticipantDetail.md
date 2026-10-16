# SearchQosParticipantDetail

该接口用于查询企业内在线会议或历史会议的与会者QoS数据。仅旗舰版企业/标准版企业的企业管理员有权限查询。
> 仪表盘的QoS统计功能需要申请才能开通。请联系华为销售人员，并提供华为云会议企业ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/metrics/conference/participant/qos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --confType
    required    string    query    会议类别。
    * online：在线会议，在召开的会议
    * history：历史会议，已召开的会议
  --confUUID
    required    string    query    会议UUID。
  --participantID
    required    string    query    与会者标识。
  --qosType
    required    string    query    Qos类型。
    - audio：音频
    - video：视频
    - screen：屏幕共享
    - cpu：cpu
```

## 请求示例

1. 执行 `hcloud Meeting SearchQosParticipantDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchQosParticipantDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud Meeting SearchQosParticipantDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user.confUUID
    string    会议的UUID。
  user.conferenceID
    string    会议ID。
  user.participantID
    string    与会者标识。
  user.userUUID
    string    用户UUID。
  user.displayName
    string    与会者的名称。
  user.deptName
    string    部门名称。
  user.terminalType
    string    入会终端类型。
    - PC: PC机
    - MOBILE: 手机
    - PAD：PAD设备
    - MAC：MAC设备
    - WEB：WEB方式入会，如通过WebRTC入会
    - ROOM: 会议室
    - 硬件终端：显示具体的硬件设备类型，如TE50, HUAWEI IDEAHUB, CISCO等
    - OTHER: 其他设备
  user.role
    string    与会者角色。
    - host：主持人
    - guest：来宾
    - audience：观众
  user.ipAddress
    string    与会者的IP地址。
  user.country
    string    国家。
  user.province
    string    省市（仅限中国）。
  user.city
    string    城市（仅限中国）。
  user.appVersion
    string    华为云会议APP版本。
  user.joinTime
    integer    入会时间(UTC时间), Unix时间戳（单位毫秒）。
  user.leftTime
    integer    离会时间(UTC时间), Unix时间戳（单位毫秒）。
    > * 与会者未离会：leftTime = 0
    > * 与会者已离会：leftTime = 实际离会时间
  user.systemInfo
    string    终端操作系统信息。
  user.networkType
    string    网络类型。
  user.alarm
    string    总体告警。
    * YES：音频（发送/接收），视频（发送/接收），屏幕共享（发送/接收），CPU任一项产生告警，总体告警状态即为 YES
    * NO：无告警
  user.audioAlarmSend
    string    音频发送告警。
    * YES ：发送音频的抖动，时延，丢包率任一项产生阈值告警，则音频发送告警状态为YES
    * NO：发送音频无告警
  user.videoAlarmSend
    string    视频发送告警。
    * YES ：发送视频的抖动，时延，丢包率任一项产生阈值告警，则视频发送告警状态为YES
    * NO：发送视频无告警
  user.screenAlarmSend
    string    屏幕共享发送告警。
    * YES：发送屏幕共享的抖动，时延，丢包率任一项产生阈值告警，则屏幕共享发送告警状态为YES
    * NO：发送屏幕共享无告警
  user.audioAlarmRec
    string    音频接收告警。
    * YES：接收音频的抖动，时延，丢包率任一项产生阈值告警，则音频接收告警状态为YES
    * NO：接收音频无告警
  user.videoAlarmRec
    string    视频接收告警。
    * YES：接收视频的抖动，时延，丢包率任一项产生阈值告警，则视频接收告警状态为YES
    * NO：接收视频无告警
  user.screenAlarmRec
    string    屏幕共享接收告警。
    * YES：接收屏幕共享的抖动，时延，丢包率任一项产生阈值告警，则屏幕共享接收告警状态为YES
    * NO：接收屏幕共享无告警
  user.cpuAlarm
    string    CPU告警。
    * YES：端侧的APP最大CPU使用率或系统最大CPU使用率任一项产生阈值告警，则CPU告警状态为YES
    * NO：CPU无告警
  user.microphoneInfo
    string    麦克风。
  user.speakerInfo
    string    扬声器。
  user.cameraInfo
    string    摄像头。
  user.dataCenter
    string    数据中心。
  user.leftReason
    integer    离会原因。此字段仅标识离会原因，不做为是否已离会的判断依据。正在与会人员的离会原因初始值 = 0。
    * 0：正常离会
    * 1：网络异常离会
  user.existQos
    boolean    与会者是否存在QoS数据。
    * true：存在QoS数据
    * false：不存在QoS数据
  qos.type
    string    Qos类型
    - aduio：音频
    - video：视频
    - screen：屏幕共享
    - cpu：cpu
  qos.send.bitrate.[N].time
    string    Qos时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.send.bitrate.[N].value
    string    QoS值。
  qos.send.latency.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.send.latency.[N].value
    integer    QoS值。
  qos.send.latency.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.send.latency.[N].threshold
    integer    该时间点的阈值。
  qos.send.jitter.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.send.jitter.[N].value
    integer    QoS值。
  qos.send.jitter.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.send.jitter.[N].threshold
    integer    该时间点的阈值。
  qos.send.packet_loss_max.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.send.packet_loss_max.[N].value
    integer    QoS值。
  qos.send.packet_loss_max.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.send.packet_loss_max.[N].threshold
    integer    该时间点的阈值。
  qos.send.resolution.[N].time
    string    Qos时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.send.resolution.[N].value
    string    QoS值。
  qos.send.frame.[N].time
    string    Qos时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.send.frame.[N].value
    string    QoS值。
  qos.receive.bitrate.[N].time
    string    Qos时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.receive.bitrate.[N].value
    string    QoS值。
  qos.receive.latency.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.receive.latency.[N].value
    integer    QoS值。
  qos.receive.latency.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.receive.latency.[N].threshold
    integer    该时间点的阈值。
  qos.receive.jitter.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.receive.jitter.[N].value
    integer    QoS值。
  qos.receive.jitter.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.receive.jitter.[N].threshold
    integer    该时间点的阈值。
  qos.receive.packet_loss_max.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.receive.packet_loss_max.[N].value
    integer    QoS值。
  qos.receive.packet_loss_max.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.receive.packet_loss_max.[N].threshold
    integer    该时间点的阈值。
  qos.receive.resolution.[N].time
    string    Qos时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.receive.resolution.[N].value
    string    QoS值。
  qos.receive.frame.[N].time
    string    Qos时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.receive.frame.[N].value
    string    QoS值。
  qos.cpu.client_cpu_max.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.cpu.client_cpu_max.[N].value
    integer    QoS值。
  qos.cpu.client_cpu_max.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.cpu.client_cpu_max.[N].threshold
    integer    该时间点的阈值。
  qos.cpu.system_cpu_max.[N].time
    string    QoS时间点, UTC时间，格式：yyyy-MM-ddTHH:mm:ss.SSSZ。
  qos.cpu.system_cpu_max.[N].value
    integer    QoS值。
  qos.cpu.system_cpu_max.[N].alarm
    boolean    该时间点是否有阈值告警。
    * true: 阈值告警
    * false: 无阈值告警
  qos.cpu.system_cpu_max.[N].threshold
    integer    该时间点的阈值。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
    "city": "杭州市",
    "confUUID": "a3d9a31c8af211eb8075a12479434adb",
    "conferenceID": "98909587",
    "country": "中国",
    "cpuAlarm": "NO",
    "dataCenter": "Region-China-2",
    "deptName": "xxx部门",
    "displayName": "杭州分部",
    "ipAddress": "xxx.xxx.xxx.xxx",
    "joinTime": 1618221040984,
    "leftReason": 0,
    "leftTime": 1618221294256,
    "microphoneInfo": "Microphone (2- High Definition Audio Device)",
    "networkType": "wired ethernet",
    "participantID": "a9625nh0n0nin090h0vvgjk99gvh2gqg",
    "province": "浙江省",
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
