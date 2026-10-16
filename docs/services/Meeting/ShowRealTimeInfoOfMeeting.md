# ShowRealTimeInfoOfMeeting

该接口用于查询正在召开的会议实时信息。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/control/conferences/realTimeInfo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
```

## 请求示例

```bash
hcloud Meeting ShowRealTimeInfoOfMeeting --cli-profile=profileName --X-Conference-Authorization=value --conferenceID=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attendees.[N].accountID
    string    与会者的华为云会议帐号。
  attendees.[N].userUUID
    string    与会者的用户UUID。
  attendees.[N].name
    string    与会者名称。
  attendees.[N].phone
    string    与会者号码。
  attendees.[N].phoneLeft
    string    设备为三屏智真时的左屏号码。
    > 该参数将废弃，请勿使用。
  attendees.[N].phoneRight
    string    设备为三屏智真时的右屏号码。
    > 该参数将废弃，请勿使用。
  participants.[N].pid
    string    与会者标识。
  participants.[N].name
    string    与会者名称。
  participants.[N].phone
    string    与会者号码。
  participants.[N].state
    integer    用户状态。
    - 0: 会议中
    - 1: 正在呼叫
    - 2: 正在加入会议
    > 若会场未入会或已离会，则不会显示于在线会场列表。
  participants.[N].video
    integer    音视频能力。
    - 0: 音频
    - 1: 视频
  participants.[N].mute
    integer    麦克风状态。
    - 0: 麦克风打开
    - 1: 麦克风关闭
  participants.[N].hand
    integer    与会者举手状态。
    - 0: 未举手
    - 1: 举手
  confInfo.chairID
    string    主持人与会者标识。
  confInfo.coHosts.[N]
    array<string>    联席主持人会场id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attendees": [
    {
      "name": "北京会场",
      "phone": "+991116006766",
      "userUUID": "ff80808167ef1edf0167f339533d05a6"
    }
  ],
  "confInfo": {
    "chairID": "19ec603353bc11eab6b7a71f8c3e47c3",
    "coHosts": [
      "e4286e9c3cca11ef813235922d0586e5"
    ]
  },
  "participants": [
    {
      "hand": 0,
      "mute": 0,
      "name": "北京会场",
      "phone": "+991116006766",
      "pid": "19ec603353bc11eab6b7a71f8c3e47c3",
      "state": 0,
      "video": 1
    },
    {
      "hand": 0,
      "mute": 0,
      "name": "上海会场",
      "phone": "+991112939613",
      "pid": "e4286e9c3cca11ef813235922d0586e5",
      "state": 0,
      "video": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
