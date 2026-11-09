# CreateWebinar

该接口用于创建网络研讨会。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/wss/webinar/open/conferences`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --duration
    required    integer    body    网络研讨会持续时长，单位分钟，取值范围[15,1440]。
  --startTime
    required    string    body    网络研讨会开始时间（UTC时间），格式“yyyy-MM-dd HH:mm”。
  --subject
    required    string    body    网络研讨会主题。长度限制为128个字符。
  --timeZoneId
    required    integer    body    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
    > * 举例：“timeZoneID”:"26"，则通过华为云会议发送的会议通知中的时间将会标记为如“2021/11/11 星期四 00:00 - 02:00 (GMT) 格林威治标准时间:都柏林, 爱丁堡, 里斯本, 伦敦”。
  --vmrID
    required    string    body    绑定给当前创建网络研讨会帐号的VMR ID。通过[[查询云会议室及个人会议ID](https://support.huaweicloud.com/api-meeting/meeting_21_1106.html)](tag:hws)[[查询云会议室及个人会议ID](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_1106.html)](tag:hk)接口获取。
    > * vmrID取上述查询接口中返回的id，不是vmrId。
    > * 创建网络研讨会时，使用vmrMode=2的VMR。
  --attendees.[N].appId
    optional    string    body    App ID。如果是APP ID鉴权场景，此项必填。参考[[App ID的申请](https://support.huaweicloud.com/devg-meeting/meeting_20_0011.html#section1)](tag:hws)[[App ID的申请](https://support.huaweicloud.com/intl/zh-cn/devg-meeting/meeting_20_0011.html#section1)](tag:hk)。
  --attendees.[N].deptName
    optional    string    body    部门名称，最大128字符。
  --attendees.[N].email
    optional    string    body    邮件地址。需要发邮件通知时填写。
  --attendees.[N].isHardTerminal
    optional    boolean    body    是否硬终端（会议室或硬终端）。
  --attendees.[N].phone
    optional    string    body    号码。支持SIP号码或者手机号码。
    * 如果是帐号/密码鉴权场景：必填
    * 如果是APP ID鉴权场景：选填
    > * 号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)接口录获取。返回的number是SIP号码，phone是手机号码
    > * 填SIP号码系统会呼叫对应的软终端或者硬终端；填手机号码系统会呼叫手机
    > * 呼叫手机需要开通PSTN权限，否则无法呼叫
  --attendees.[N].sms
    optional    string    body    短信通知的手机号码。需要发短信通知时填写。
  --attendees.[N].userAccount
    optional    string    body    嘉宾的帐号。
    * 如果是帐号/密码鉴权场景: 选填，表示华为云会议帐号ID
    * 如果是APP ID鉴权场景：必填，表示第三方的User ID，同时需要携带参数appId
  --attendees.[N].userName
    optional    string    body    嘉宾的名称。长度限制为96个字符。
  --audiencePasswd
    optional    string    body    观众密码（4-16位长度的纯数字)。不指定则系统自动生成。
  --audienceScope
    optional    integer    body    观众入会范围。仅callRestriction设置成true后生效。
    * 0: 所有用户
    * 2: 企业内用户和被邀请用户
  --auxAddress
    optional    string    body    辅流直播推流地址，在录播类型为 :直播、直播+录播时有效。最大不超过255个字符。
  --callRestriction
    optional    boolean    body    入会范围开关。
    * false：不限制入会范围
    * true：限制入会范围
  --description
    optional    string    body    网络研讨会描述，长度限制为1000个字符。
  --enableRecording
    optional    string    body    是、否 通用枚举
  --guestPasswd
    optional    string    body    嘉宾密码（4-16位长度的纯数字)。不指定则系统自动生成。
  --liveAddress
    optional    string    body    主流直播推流地址，在录播类型为 :直播、直播+录播时有效。最大不超过255个字符。
  --liveUrl
    optional    string    body    直播房间地址，在录播类型为录播+直播推流时有效。最大不超过255个字符。
  --notifySetting.enableCalendar
    optional    string    body    发送邮件日历是否开启。
    * Y：开启
    * N： 不开启
  --notifySetting.enableEmail
    optional    string    body    发送邮件是否开启。
    * Y：开启
    * N： 不开启
  --notifySetting.enableSms
    optional    string    body    发送短信通知是否开启。
    * Y：开启
    * N： 不开启
  --scope
    optional    integer    body    主持人、嘉宾入会范围 。仅callRestriction设置成true后生效。
    * 0: 所有用户
    * 2: 企业内用户
    * 3: 被邀请用户
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting CreateWebinar --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateWebinar --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attendees": [
      {
        "appId": "af87ec8167ef1edf003df339533f9741",
        "deptName": "部门A",
        "email": "alice@example.com",
        "isHardTerminal": false,
        "phone": 99111215337819478,
        "sms": "+86XXXXXXXXXXX",
        "userAccount": "alice@example.com",
        "userName": "Alice"
      }
    ],
    "audiencePasswd": 333333,
    "audienceScope": 0,
    "auxAddress": "rtmp://example/aux",
    "callRestriction": false,
    "description": "周例行网络研讨会, 周一召开。",
    "duration": 120,
    "enableRecording": "Y",
    "guestPasswd": 222222,
    "liveAddress": "rtmp://example/live",
    "liveUrl": "https://example/watch",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting CreateWebinar --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "WSS.301000014",
  "error_msg": "PARAMETER.INVALID"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 403）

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
