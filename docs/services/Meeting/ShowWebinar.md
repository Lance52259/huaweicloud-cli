# ShowWebinar

该接口用于查询指定网络研讨会的详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/wss/webinar/open/conferences/{{conference_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --conference_id
    required    string    path    网络研讨会ID。
```

## 请求示例

```bash
hcloud Meeting ShowWebinar --cli-profile=profileName --X-Access-Token=value --conference_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  conferenceId
    string    网络研讨会ID。
  corpId
    string    企业ID。
  subject
    string    网络研讨会主题。
  description
    string    网络研讨会描述。
  startTime
    string    网络研讨会开始时间（UTC时间），格式“yyyy-MM-dd HH:mm”。
  duration
    integer    网络研讨会持续时长，单位分钟，取值范围[15,1440]。
  timeZoneId
    integer    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
    > * 举例：“timeZoneID”:"26"，则通过华为云会议发送的会议通知中的时间将会标记为如“2021/11/11 星期四 00:00 - 02:00 (GMT) 格林威治标准时间:都柏林, 爱丁堡, 里斯本, 伦敦”。
  state
    string    会议状态。
    - schedule:预定状态
    - created:会议已经被创建并正在召开
    - destroyed:会议已经关闭
  scheduserId
    string    网络研讨会预订者的用户UUID。
  deptName
    string    预订者部门命名。
  scheduserName
    string    预订者名称。
  vmrPkgName
    string    网络研讨会VMR名称。
  callRestriction
    boolean    入会范围开关。
  scope
    integer    主持人、嘉宾入会范围。
    * 0: 所有用户
    * 2: 企业内用户
    * 3: 被邀请用户
  audienceScope
    integer    观众入会范围。
    * 0: 所有用户
    * 2: 企业内用户
  chairJoinUri
    string    主持人入会地址。
  chairPasswd
    string    主持人入会密码。
  guestJoinUri
    string    嘉宾入会地址。
  guestPasswd
    string    嘉宾入会密码。
  audienceJoinUri
    string    观众入会地址。
  audiencePasswd
    string    观众入会密码。
  enableRecording
    string    是、否 通用枚举
  liveAddress
    string    主流直播推流地址，在录播类型为 :直播、直播+录播时有效。最大不超过255个字符。
  auxAddress
    string    辅流直播推流地址，在录播类型为 :直播、直播+录播时有效。最大不超过255个字符。
  liveUrl
    string    直播房间地址，在录播类型为录播+直播推流时有效。最大不超过255个字符。
  notifySetting.enableCalendar
    string    发送邮件日历是否开启。
    * Y：开启
    * N： 不开启
  notifySetting.enableSms
    string    发送短信通知是否开启。
    * Y：开启
    * N： 不开启
  notifySetting.enableEmail
    string    发送邮件是否开启。
    * Y：开启
    * N： 不开启
  attendees.[N]
    array<string>    与会嘉宾名称列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attendees": [
    "zhangsan",
    "lisi"
  ],
  "audienceJoinUri": "https://meeting.huaweicloud.com/#/e16c87d9d7bbf47eed3164176fccdcc54bb7805e38e15dcd",
  "audiencePasswd": "333333",
  "audienceScope": 0,
  "callPrstriction": false,
  "chairJoinUri": "https://meeting.huaweicloud.com/#/5f1c9bcb4b7bc288987e9f6318bd29c57cfaeddb1e00a87c",
  "chairPasswd": "111111",
  "conferenceId": "924125475",
  "corpId": "123456789",
  "description": "周例行网络研讨会, 周一召开。",
  "duration": 120,
  "guestJoinUri": "https://meeting.huaweicloud.com/#/c450585791e5ededbf7943ac6936d87695be07d073fe5125",
  "guestPasswd": "222222",
  "language": "zh-CN",
  "scheduserId": "00063ba95c5d4607a2e78bc5a63a8eca",
  "scheduserName": "zhangsan",
  "scope": 0,
  "startTime": "2020-12-12 09:30",
  "state": "schedule",
  "subject": "周例行网络研讨会",
  "timeZoneId": 56,
  "vmrPkgName": "网络研讨会5961"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "WSS.301000099",
  "error_msg": "PARAM.SYSTEM.ERROR"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
