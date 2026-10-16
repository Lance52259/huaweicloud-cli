# UpdateRecurringSubMeeting

该接口用于修改已预约的周期性会议的子会议。会议开始后，不能被修改。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/management/conferences/cyclesubconf`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --X-Authorization-Type
    optional    string    header    标识是否为第三方portal过来的请求。
    > 该参数将废弃，请勿使用。
  --X-Site-Id
    optional    string    header    用于区分到哪个HCSO站点鉴权。
    > 该参数将废弃，请勿使用。
  --conferenceID
    required    string    query    会议ID。
  --userUUID
    optional    string    query    用户的UUID。
    > 该参数将废弃，请勿使用。
  --cycleSubConfID
    required    string    body    子会议UUID。
  --length
    required    integer    body    会议持续时长，单位分钟。默认30分钟。最大1440分钟（24小时），最小15分钟。
  --mediaTypes
    required    string    body    会议的媒体类型。
    * Voice：语音会议
    * HDVideo：视频会议
  --startTime
    required    string    body    会议开始时间（UTC时间）。格式：yyyy-MM-dd HH:mm。
    > * 如果没有指定开始时间或填空串，则表示会议马上开始
    > * 时间是UTC时间，即0时区的时间
  --confConfigInfo.allowGuestStartConf
    optional    boolean    body    是否允许来宾启动会议。
    - false:禁止来宾启动会议
    - true：允许来宾启动会议
    > 仅随机会议ID的会议生效。
  --confConfigInfo.audienceCallInRestriction
    optional    integer    body    允许加入网络研讨会的观众范围。
    - 0：所有用户
    - 2：企业内用户和被邀请用户
  --confConfigInfo.callInRestriction
    optional    integer    body    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  --confConfigInfo.enableWaitingRoom
    optional    boolean    body    是否启用等候室。
  --confConfigInfo.showAudienceCountInfo.baseAudienceCount
    optional    integer    body    基础人数。范围是0~10000。
  --confConfigInfo.showAudienceCountInfo.multiple
    optional    number    body    倍增倍数。范围是1~10, 支持设置到小数点后1位。
  --confConfigInfo.showAudienceCountInfo.showAudienceMode
    optional    integer    body    观众显示策略。
    * 0：不显示
    * 1：倍增显示与会人数。基于实时与会人数或累计与会人次（假设为N），可以再进行倍增设置。支持设置倍增倍数X和基础人数Y，设置后，显示的人数为：N*X+Y
  --description
    optional    string    body    会议描述，长度限制为200个字符。
  --isAutoRecord
    optional    integer    body    会议是否自动启动录制，在录播类型为：录播、录播+直播时才生效。默认为不自动启动。
    * 1：自动启动录制
    * 0：不自动启动录制
  --recordAuthType
    optional    integer    body    录播观看鉴权方式，在录播类型为:录播、直播+录播时有效。
    * 0：可通过链接观看/下载
    * 1：企业用户可观看/下载
    * 2：与会者可观看/下载
```

## 请求示例

1. 执行 `hcloud Meeting UpdateRecurringSubMeeting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateRecurringSubMeeting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "confConfigInfo": {
      "allowGuestStartConf": true,
      "audienceCallInRestriction": 1,
      "callInRestriction": 1,
      "enableWaitingRoom": true,
      "showAudienceCountInfo": {
        "baseAudienceCount": 1,
        "multiple": 1,
        "showAudienceMode": 1
      }
    },
    "cycleSubConfID": "value",
    "description": "value",
    "isAutoRecord": 1,
    "length": 1,
    "mediaTypes": "value",
    "recordAuthType": 1,
    "startTime": "value"
  },
  "query": {
    "conferenceID": "value",
    "userUUID": "value"
  }
}
```

```bash
hcloud Meeting UpdateRecurringSubMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070005",
  "error_msg": "CONF_DATA_NOT_FOUND"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
