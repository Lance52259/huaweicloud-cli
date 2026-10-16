# SearchQosParticipants

该接口用于查询企业内在线会议或历史会议的与会者QoS告警。仅旗舰版企业/标准版企业的企业管理员有权限查询。
> 仪表盘的QoS统计功能需要申请才能开通。请联系华为销售人员，并提供华为云会议企业ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/metrics/conference/participants`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --confType
    required    string    query    会议类别。
    * online：在线会议，正在召开的会议
    * history：历史会议，已结束的会议
  --confUUID
    required    string    query    会议UUID。
  --limit
    optional    integer    query    查询的条目数量。
    * 取值：1-500，默认值为20。
  --offset
    optional    integer    query    查询偏移量。
    * 取值：大于等于0，默认值为0。
    * 大于等于最大条目数量，则返回最后一页的数据。
  --searchKey
    optional    string    query    查询条件。与会者名称可作为搜索内容。长度限制为1-512个字符。
```

## 请求示例

1. 执行 `hcloud Meeting SearchQosParticipants --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchQosParticipants --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud Meeting SearchQosParticipants --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数。
  limit
    integer    查询条目数量。
  offset
    integer    查询偏移量。
  data.[N].confUUID
    string    会议的UUID。
  data.[N].conferenceID
    string    会议ID。
  data.[N].participantID
    string    与会者标识。
  data.[N].userUUID
    string    用户UUID。
  data.[N].displayName
    string    与会者的名称。
  data.[N].deptName
    string    部门名称。
  data.[N].terminalType
    string    入会终端类型。
    - PC: PC机
    - MOBILE: 手机
    - PAD：PAD设备
    - MAC：MAC设备
    - WEB：WEB方式入会，如通过WebRTC入会
    - ROOM: 会议室
    - 硬件终端：显示具体的硬件设备类型，如TE50, HUAWEI IDEAHUB, CISCO等
    - OTHER: 其他设备
  data.[N].role
    string    与会者角色。
    - host：主持人
    - guest：来宾
    - audience：观众
  data.[N].ipAddress
    string    与会者的IP地址。
  data.[N].country
    string    国家。
  data.[N].province
    string    省市（仅限中国）。
  data.[N].city
    string    城市（仅限中国）。
  data.[N].appVersion
    string    华为云会议APP版本。
  data.[N].joinTime
    integer    入会时间(UTC时间), Unix时间戳（单位毫秒）。
  data.[N].leftTime
    integer    离会时间(UTC时间), Unix时间戳（单位毫秒）。
    > * 与会者未离会：leftTime = 0
    > * 与会者已离会：leftTime = 实际离会时间
  data.[N].systemInfo
    string    终端操作系统信息。
  data.[N].networkType
    string    网络类型。
  data.[N].alarm
    string    总体告警。
    * YES：音频（发送/接收），视频（发送/接收），屏幕共享（发送/接收），CPU任一项产生告警，总体告警状态即为 YES
    * NO：无告警
  data.[N].audioAlarmSend
    string    音频发送告警。
    * YES ：发送音频的抖动，时延，丢包率任一项产生阈值告警，则音频发送告警状态为YES
    * NO：发送音频无告警
  data.[N].videoAlarmSend
    string    视频发送告警。
    * YES ：发送视频的抖动，时延，丢包率任一项产生阈值告警，则视频发送告警状态为YES
    * NO：发送视频无告警
  data.[N].screenAlarmSend
    string    屏幕共享发送告警。
    * YES：发送屏幕共享的抖动，时延，丢包率任一项产生阈值告警，则屏幕共享发送告警状态为YES
    * NO：发送屏幕共享无告警
  data.[N].audioAlarmRec
    string    音频接收告警。
    * YES：接收音频的抖动，时延，丢包率任一项产生阈值告警，则音频接收告警状态为YES
    * NO：接收音频无告警
  data.[N].videoAlarmRec
    string    视频接收告警。
    * YES：接收视频的抖动，时延，丢包率任一项产生阈值告警，则视频接收告警状态为YES
    * NO：接收视频无告警
  data.[N].screenAlarmRec
    string    屏幕共享接收告警。
    * YES：接收屏幕共享的抖动，时延，丢包率任一项产生阈值告警，则屏幕共享接收告警状态为YES
    * NO：接收屏幕共享无告警
  data.[N].cpuAlarm
    string    CPU告警。
    * YES：端侧的APP最大CPU使用率或系统最大CPU使用率任一项产生阈值告警，则CPU告警状态为YES
    * NO：CPU无告警
  data.[N].microphoneInfo
    string    麦克风。
  data.[N].speakerInfo
    string    扬声器。
  data.[N].cameraInfo
    string    摄像头。
  data.[N].dataCenter
    string    数据中心。
  data.[N].leftReason
    integer    离会原因。此字段仅标识离会原因，不做为是否已离会的判断依据。正在与会人员的离会原因初始值 = 0。
    * 0：正常离会
    * 1：网络异常离会
  data.[N].existQos
    boolean    与会者是否存在QoS数据。
    * true：存在QoS数据
    * false：不存在QoS数据
```

## 输出示例

### 成功响应示例（HTTP 200）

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
      "city": "成都市",
      "confUUID": "a3d9a31c8af211eb8075a12479434adb",
      "conferenceID": "98909587",
      "country": "中国",
      "cpuAlarm": "NO",
      "dataCenter": "Region-China-2",
      "deptName": "xxx部门",
      "displayName": "深圳分部",
      "existQos": false,
      "ipAddress": "xxx.xxx.xxx.xxx",
      "joinTime": 1618220940926,
      "leftReason": 0,
      "leftTime": 1618221194202,
      "microphoneInfo": "Microphone Array (Realtek(R) Audio)",
      "networkType": "wifi",
      "participantID": "kxxwoo5hmo9khlmggklawbwiwfl999bw",
      "province": "四川省",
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
      "city": "杭州市",
      "confUUID": "a3d9a31c8af211eb8075a12479434adb",
      "conferenceID": "98909587",
      "country": "中国",
      "cpuAlarm": "NO",
      "dataCenter": "Region-China-2",
      "deptName": "xxx部门",
      "displayName": "杭州分部",
      "existQos": true,
      "ipAddress": "xxx.xxx.xxx.xxx",
      "joinTime": 1618221040984,
      "leftReason": 0,
      "leftTime": 1618221294256,
      "microphoneInfo": "Microphone (2- High Definition Audio Device)",
      "networkType": "wired ethernet",
      "participantID": "a9625nh0n0nin090h0vvgjk99gvh2gqg",
      "province": "浙江省",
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
