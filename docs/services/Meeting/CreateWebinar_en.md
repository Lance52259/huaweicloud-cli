# CreateWebinar

您可根据需要预约网络研讨会。注意：暂不支持添加外部联系人作为与会嘉宾

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/wss/webinar/open/conferences`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --duration
    required    integer    body    会议持续时长，单位分钟，取值范围[15,1440]。
  --startTime
    required    string    body    会议开始时间（UTC时间）， 格式：yyyy-MM-dd HH:mm。
  --subject
    required    string    body    主题
  --timeZoneId
    required    integer    body    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  --vmrID
    required    string    body    VMR ID, 用于识别用户开会时绑定的云会议室。最大长度不超过128个字符。
  --attendees.[N].appId
    optional    string    body    App ID，应用标识，一个应用只需创建一次。必填字段
  --attendees.[N].deptName
    optional    string    body    部门名称
  --attendees.[N].email
    optional    string    body    邮件地址。最大不超过255个字符。phone、email和sms三者需至少填写一个（用于预定、修改、取消会议的信息通知）。
  --attendees.[N].isHardTerminal
    optional    boolean    body    是否硬终端（会议室或硬终端）。
  --attendees.[N].phone
    optional    string    body    号码（可支持SIP、TEL号码格式）。最大不超过127个字符。phone、email和sms三者需至少填写一个。
  --attendees.[N].sms
    optional    string    body    短信通知的手机号码。最大不超过32个字符。phone、email和sms三者需至少填写一个。（用于预定、修改、取消会议的信息通知）。
  --attendees.[N].userAccount
    optional    string    body    与会者的账号ID。如果是账号/密码鉴权场景，表示华为云会议帐号ID。如果是APP ID鉴权场景，表示第三方的User ID。必填字段
  --attendees.[N].userName
    optional    string    body    与会者名称或昵称。长度限制为96个字符
  --audiencePasswd
    optional    string    body    自定义观众入会密码, 4-16位数字，不能与嘉宾密码相同；不指定则系统自动创建。
  --audienceScope
    optional    integer    body    观众入会范围 0: 所有用户 2: 企业内用户和被邀请用户; 默认值 0。
  --callRestriction
    optional    boolean    body    入会范围开关
  --description
    optional    string    body    描述
  --enableRecording
    optional    string    body    是、否 通用枚举
  --guestPasswd
    optional    string    body    自定义嘉宾入会密码, 4-16位数字，不能与观众密码相同；不指定则系统自动创建。
  --notifySetting.enableCalendar
    optional    string    body    发送邮件日历是否开启，"Y" 开启，"N" 不开启。
  --notifySetting.enableEmail
    optional    string    body    短信通知是否开启，"Y" 开启，"N" 不开启。
  --notifySetting.enableSms
    optional    string    body    短信通知是否开启，"Y" 开启，"N" 不开启。
  --scope
    optional    integer    body    主持人、嘉宾入会范围  0: 所有用户 1: 非匿名用户（手机pstn入会视为匿名入会） 2: 企业内用户 3: 被邀请用户; 默认值 0。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting CreateWebinar --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CreateWebinar --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attendees": [
      {
        "appId": "af87ec8167ef1edf003df339533f9741",
        "deptName": "部门A",
        "email": "alice@example.com",
        "isHardTerminal": false,
        "phone": "+86XXXXXXXXXXX",
        "sms": "+86XXXXXXXXXXX",
        "userAccount": "alice@example.com",
        "userName": "Alice"
      }
    ],
    "audiencePasswd": 333333,
    "audienceScope": 0,
    "callRestriction": false,
    "description": "周例行网络研讨会, 周一召开。",
    "duration": 120,
    "enableRecording": "Y",
    "guestPasswd": 222222,
    "notifySetting": {
      "enableCalendar": "Y",
      "enableEmail": "N",
      "enableSms": "Y"
    },
    "scope": 0,
    "startTime": "2020-12-12 09:30",
    "subject": "周例行网络研讨会",
    "timeZoneId": 56,
    "vmrID": "ff80808167ef1edf0167f339533f05a8"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting CreateWebinar --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  attendees.[N]
    array<string>    与会人账号。
```

## Output Examples

### Successful response example (HTTP 200)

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
  "vmrPkgName": "网络研讨会资源_1000人"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "WSS.301000014",
  "error_msg": "PARAMETER.INVALID"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 403)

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
