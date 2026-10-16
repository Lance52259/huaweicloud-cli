# ShowWebinar

根据conference_id查询网络研讨会详情。

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/wss/webinar/open/conferences/{{conference_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --conference_id
    required    string    path    Meeting ID.
```

## Examples

```bash
hcloud Meeting ShowWebinar --cli-profile=profileName --X-Access-Token=value --conference_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  conferenceId
    string    Meeting ID.
  corpId
    string    Enterprise ID.
  subject
    string    主题
  description
    string    描述
  startTime
    string    开始时间
  duration
    integer    时长，单位分钟
  timeZoneId
    integer    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  state
    string    会议状态。
    - schedule:预定状态
    - created:会议已经被创建并正在召开
    - destroyed:会议已经关闭
  scheduserId
    string    会议预订者ID
  deptName
    string    预订人部门
  scheduserName
    string    会议预订者帐号名称。长度最大限制为96个字符。
  vmrPkgName
    string    网络研讨会资源名
  callRestriction
    boolean    入会范围开关
  scope
    integer    主持人、嘉宾入会范围  0: 所有用户 1: 非匿名用户（手机pstn入会视为匿名入会） 2: 企业内用户 3: 被邀请用户。
  audienceScope
    integer    观众入会范围 0: 所有用户 2: 企业内用户和被邀请用户。
  chairJoinUri
    string    主持人入会地址。
  chairPasswd
    string    主持人密码。
  guestJoinUri
    string    嘉宾入会地址。
  guestPasswd
    string    嘉宾密码。
  audienceJoinUri
    string    观众入会地址。
  audiencePasswd
    string    观众密码。
  enableRecording
    string    是、否 通用枚举
  notifySetting.enableCalendar
    string    发送邮件日历是否开启，"Y" 开启，"N" 不开启。
  notifySetting.enableSms
    string    短信通知是否开启，"Y" 开启，"N" 不开启。
  notifySetting.enableEmail
    string    短信通知是否开启，"Y" 开启，"N" 不开启。
  attendees.[N]
    array<string>    与会人账号。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audienceJoinUri": "https://meeting.huaweicloud.com/#/j/900522349/e16c87d9d7bbf47eed3164176fccdcc54bb7805e38e15dcd",
  "audiencePasswd": 333333,
  "audienceScope": 0,
  "callRestriction": false,
  "chairJoinUri": "https://meeting.huaweicloud.com/#/j/900522349/5f1c9bcb4b7bc288987e9f6318bd29c57cfaeddb1e00a87c",
  "chairPasswd": 111111,
  "conferenceId": 924125475,
  "corpId": 11472,
  "deptName": "部门A",
  "description": "周例行网络研讨会, 周一召开。",
  "duration": 120,
  "enableRecording": "Y",
  "guestJoinUri": "https://meeting.huaweicloud.com/#/j/900522349/c450585791e5ededbf7943ac6936d87695be07d073fe5125",
  "guestPasswd": 222222,
  "scheduserId": "00063ba95c5d4607a2e78bc5a63a8eca",
  "scheduserName": "Alice",
  "scope": 0,
  "startTime": "2020-12-12 09:30",
  "state": "schedule",
  "subject": "周例行网络研讨会",
  "timeZoneId": 56,
  "vmrPkgName": "网络研讨会资源_1000人"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "WSS.301000099",
  "error_msg": "PARAM.SYSTEM.ERROR"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
