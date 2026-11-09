# UpdateRecurringMeeting

该接口用于修改已预约的周期性会议。会议开始后，不能被修改。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/management/cycleconferences`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --mediaTypes
    required    string    body    会议的媒体类型。
    - Voice: 语音会议
    - HDVideo: 视频会议
  --attendees.[N].accountId
    optional    string    body    与会者的帐号。
    * 如果是帐号/密码鉴权场景：选填，表示华为云会议帐号
    * 如果是APPID鉴权场景：必填，表示第三方的User ID，同时需要携带参数appId
  --attendees.[N].address
    optional    string    body    预留字段，终端所在会议室信息。
  --attendees.[N].appId
    optional    string    body    App ID。如果是APP ID鉴权场景，此项必填。参考[[App ID的申请](https://support.huaweicloud.com/devg-meeting/meeting_20_0011.html#section1)](tag:hws)[[App ID的申请](https://support.huaweicloud.com/intl/zh-cn/devg-meeting/meeting_20_0011.html#section1)](tag:hk)。
  --attendees.[N].deptName
    optional    string    body    部门名称。最大不超过128个字符。
  --attendees.[N].deptUUID
    optional    string    body    部门ID。
  --attendees.[N].email
    optional    string    body    邮箱地址。需要发邮件通知时填写。
  --attendees.[N].isAutoInvite
    optional    integer    body    会议开始时是否自动邀请该与会者。默认值由企业级配置决定。
    - 0: 不自动邀请
    - 1: 自动邀请
    > 仅并发会议资源的随机会议ID会议才生效。
  --attendees.[N].isMute
    optional    integer    body    用户入会时是否需要自动静音。默认不静音。
    - 0: 不需要静音
    - 1: 需要静音
    > 仅会中邀请与会者时生效。
  --attendees.[N].name
    optional    string    body    与会者名称。长度限制为96个字符。
  --attendees.[N].phone
    optional    string    body    号码。支持SIP号码或者手机号码。
    * 如果是帐号/密码鉴权场景：必填
    * 如果是APP ID鉴权场景：选填
    > * 号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)接口录获取。返回的number是SIP号码，phone是手机号码
    > * 填SIP号码系统会呼叫对应的软终端或者硬终端；填手机号码系统会呼叫手机
    > * 呼叫手机需要开通PSTN权限，否则无法呼叫
  --attendees.[N].phone2
    optional    string    body    预留字段，取值类型同phone。
  --attendees.[N].phone3
    optional    string    body    预留字段，取值类型同phone。
  --attendees.[N].role
    optional    integer    body    会议中的角色。默认为普通与会者。
    - 0: 普通与会者
    - 1: 会议主持人
  --attendees.[N].sms
    optional    string    body    短信通知的手机号码。需要发短信通知时填写。
  --attendees.[N].type
    optional    string    body    终端类型，类型枚举如下：
    * normal: 软终端
    * terminal: 会议室或硬终端
    * outside: 外部与会人
    * mobile: 用户手机号码
    * ideahub：ideahub
    * board: 电子白板（SmartRooms），含Maxhub、海信大屏、IdeaHub B2
    * hwvision：华为智慧屏TV
  --attendees.[N].uniqueType
    optional    integer    body    企业内唯一会场标识, 0标识为普通与会者，1标识为企业内唯一会场; uniqueType 为1， 同时type要指定为customnumber
  --attendees.[N].userUUID
    optional    string    body    与会者的用户UUID。
  --auxAddress
    optional    string    body    辅流直播推流地址，在录播类型为 :直播、直播+录播时有效。最大不超过255个字符。
  --concurrentParticipants
    optional    integer    body    会议最大与会人数。默认值0。
    * 0：无限制
    * 大于0：会议最大与会人数
  --confConfigInfo.allowGuestStartConf
    optional    boolean    body    是否允许来宾启动会议。
    - true: 允许来宾启动会议
    - false: 禁止来宾启动会议
    > 仅随机会议ID的会议生效。
  --confConfigInfo.callInRestriction
    optional    integer    body    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  --confConfigInfo.enableWaitingRoom
    optional    boolean    body    开启或者关闭等候室。
    * true：开启
    * false：不开启
  --confConfigInfo.guestPwd
    optional    string    body    来宾密码（4-16位长度的纯数字）。
  --confConfigInfo.isAutoMute
    optional    boolean    body    来宾入会,软终端是否自动静音。默认值由企业级配置决定。
    - true: 自动静音
    - false: 不自动静音
  --confConfigInfo.isGuestCameraOn
    optional    boolean    body    来宾入会是否开启摄像头。
    * true：开启
    * false：不开启
  --confConfigInfo.isGuestFreePwd
    optional    boolean    body    是否来宾免密。
    - true: 免密
    - false: 需要密码
    > 仅随机会议ID的会议生效。
  --confConfigInfo.isHardTerminalAutoMute
    optional    boolean    body    来宾入会,硬终端是否自动静音。默认值由企业级配置决定。
    - true: 自动静音
    - false: 不自动静音
  --confConfigInfo.isHostCameraOn
    optional    boolean    body    主持人入会是否开启摄像头。
    * true：开启
    * false：不开启
  --confConfigInfo.isSendCalendar
    optional    boolean    body    是否需要发送会议邮件日历通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
  --confConfigInfo.isSendNotify
    optional    boolean    body    是否需要发送会议邮件通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
  --confConfigInfo.isSendSms
    optional    boolean    body    是否需要发送会议短信通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
    > 只有正式商用企业才有发送会议短信通知的权限，免费企业即使isSendSms设置成true也不会发送会议短信通知。
  --confConfigInfo.prolongLength
    optional    integer    body    自动延长会议时长（取值范围0-60）。
    * 0：表示会议到点自动结束，不延长会议
    * 其他：表示自动延长的时长
    > * 自动结束会议是按照会议时长计算。比如预定的会议是9:00开始11:00结束，会议时长2个小时，如果与会者8:00就加入会议了，那会议在10:00就会自动结束
    > * 设置成其他值时，只要会中还有与会者，会议自动多次延长
  --confConfigInfo.vmrIDType
    optional    integer    body    云会议室的会议ID模式。
    * 0：固定会议ID
    * 1：随机会议ID
  --confResType
    optional    integer    body    会议资源类型，此参数创建后不支持修改： 
    * 0: 并发
    * 1: 云会议室
    * 2: 网络研讨会
    * 3: 预留模式，暂未开放
  --cycleParams.cycle
    optional    string    body    周期类型。
    - Day: 天
    - Week: 星期
    - Month: 月
  --cycleParams.endDate
    optional    string    body    周期会议的结束日期，格式：YYYY-MM-DD。
    开始日期和结束日期间的时间间隔最长不能超过1年。开始日期和结束日期之间最多允许50个子会议，若超过50个子会议，会自动调整结束日期。
    > 日期是timeZoneID指定的时区的日期，非UTC时间的日期。
  --cycleParams.interval
    optional    integer    body    子会议间隔。
    - cycle选择了Day，表示每几天召开一次，取值范围[1,15]
    - cycle选择了Week，表示每几周召开一次，取值范围[1,5]
    - cycle选择了Month，Interval表示隔几月，取值范围[1,3]
  --cycleParams.point.[N]
    optional    array<integer>    body    周期内的会议召开点。仅当按周和月时有效。
    - cycle选择了Week，point中填入了两个元素1和3，则表示每个周一和周三召开会议，0表示周日
    - cycle选择了Month，point中填入了12和20则表示每个月的12号和20号召开会议，取值范围为[1,31]，若当月没有该值，则为月末
  --cycleParams.preRemindDays
    optional    integer    body    提前通知天数。所有与会者在每个子会议开始前N天收到会议通知。取值范围[0,30]。
    默认值是1。
  --cycleParams.startDate
    optional    string    body    周期会议的开始日期，格式：YYYY-MM-DD。
    开始日期不能早于当前日期。
    > 日期是timeZoneID指定的时区的日期，非UTC时间的日期。
  --encryptMode
    optional    integer    body    会议媒体加密模式。默认值由企业级的配置填充。
    - 0: 自适应加密
    - 1: 强制加密
    - 2: 不加密
  --groupuri
    optional    string    body    软终端创建即时会议时在当前字段带临时群组ID，由服务器在邀请其他与会者时在或者conference-info头域中携带。长度限制为31个字符。
  --isAutoRecord
    optional    integer    body    会议是否自动启动录制，在录播类型为:录播、直播+录播时有效。默认为不自动启动。
    - 0: 不自动启动录制
    - 1: 自动启动录制
  --language
    optional    string    body    会议通知短信或邮件的语言。默认中文。
    - zh-CN: 简体中文
    - en-US: 美国英文
  --length
    optional    integer    body    会议持续时长，单位分钟。默认30分钟。最大1440分钟（24小时），最小15分钟。
  --liveAddress
    optional    string    body    主流直播推流地址，在录播类型为 :直播、直播+录播时有效。最大不超过255个字符。
  --recordAuthType
    optional    integer    body    录播观看鉴权方式，在录播类型为:录播、直播+录播时有效。
    - 0: 可通过链接观看/下载
    - 1: 企业用户可观看/下载
    - 2: 与会者可观看/下载
  --recordAuxStream
    optional    integer    body    是否录制辅流，在录播类型为：录播、录播+直播时有效。默认只录制视频主流，不录制辅流。
     - 0: 不录制
     - 1: 录制
  --recordType
    optional    integer    body    录播类型。默认为禁用。
    - 0: 禁用
    - 1: 直播
    - 2: 录播
    - 3: 直播+录播
  --startTime
    optional    string    body    会议开始时间（UTC时间）。格式：yyyy-MM-dd HH:mm。
    > * 创建预约会议时，如果没有指定开始时间或填空串，则表示会议马上开始
    > * 时间是UTC时间，即0时区的时间
  --subject
    optional    string    body    会议主题。最多128个字符。
  --supportSimultaneousInterpretation
    optional    boolean    body    会议是否支持同声传译。默认值false。
    * true:支持
    * false:不支持
  --timeZoneID
    optional    string    body    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
    > * 举例：“timeZoneID”:"26"，则通过华为云会议发送的会议通知中的时间将会标记为如“2021/11/11 星期四 00:00 - 02:00 (GMT) 格林威治标准时间:都柏林, 爱丁堡, 里斯本, 伦敦”。
    > * 非周期会议，如果会议通知是通过第三方系统发送，则这个字段不用填写。
  --vmrFlag
    optional    integer    body    是否使用云会议室或者个人会议ID召开预约会议。默认0。
    - 0: 不使用云会议室或者个人会议ID
    - 1: 使用云会议室或者个人会议ID
  --vmrID
    optional    string    body    绑定给当前创会帐号的VMR ID。通过[[查询云会议室及个人会议ID](https://support.huaweicloud.com/api-meeting/meeting_21_1106.html)](tag:hws)[[查询云会议室及个人会议ID](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_1106.html)](tag:hk)接口获取。
    > * vmrID取上述查询接口中返回的id，不是vmrId
    > * 创建个人会议ID的会议时，使用vmrMode=0的VMR；创建云会议室的会议时，使用vmrMode=1的VMR
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdateRecurringMeeting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateRecurringMeeting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attendees": [
      {
        "accountId": "string",
        "address": "string",
        "appId": "string",
        "deptName": "string",
        "deptUUID": "string",
        "email": "string",
        "isAutoInvite": 0,
        "isMute": 0,
        "name": "string",
        "phone": "string",
        "phone2": "string",
        "phone3": "string",
        "role": 0,
        "sms": "string",
        "type": "string",
        "uniqueType": 0,
        "userUUID": "string"
      }
    ],
    "auxAddress": "string",
    "concurrentParticipants": 0,
    "confConfigInfo": {
      "allowGuestStartConf": true,
      "callInRestriction": 0,
      "enableWaitingRoom": true,
      "guestPwd": "string",
      "isAutoMute": true,
      "isGuestCameraOn": true,
      "isGuestFreePwd": true,
      "isHardTerminalAutoMute": true,
      "isHostCameraOn": true,
      "isSendCalendar": true,
      "isSendNotify": true,
      "isSendSms": true,
      "prolongLength": 0,
      "vmrIDType": 0
    },
    "confResType": 0,
    "cycleParams": {
      "cycle": "string",
      "endDate": "string",
      "interval": 0,
      "point": [
        {}
      ],
      "preRemindDays": 0,
      "startDate": "string"
    },
    "encryptMode": 0,
    "groupuri": "string",
    "isAutoRecord": 0,
    "language": "string",
    "length": 0,
    "liveAddress": "string",
    "mediaTypes": "string",
    "recordAuthType": 0,
    "recordAuxStream": 0,
    "recordType": 0,
    "startTime": "string",
    "subject": "string",
    "supportSimultaneousInterpretation": true,
    "timeZoneID": "string",
    "vmrFlag": 0,
    "vmrID": "string"
  },
  "query": {
    "conferenceID": "value",
    "userUUID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdateRecurringMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].conferenceID
    string    会议ID。
  [N].subject
    string    会议主题。
  [N].size
    integer    会议预约时添加的会议者数量。
  [N].timeZoneID
    string    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
  [N].startTime
    string    会议起始时间 (YYYY-MM-DD HH:MM )。
  [N].endTime
    string    会议结束时间 (YYYY-MM-DD HH:MM )。
  [N].mediaTypes
    string    会议的媒体类型。
    由1个或多个枚举String组成，多个枚举时，每个枚举值之间通过”,”逗号分隔。
    - Voice: 语音
    - Video: 标清视频
    - HDVideo: 高清视频
    - Data: 数据
  [N].conferenceState
    string    会议状态。
    - Schedule: 预定状态
    - Creating: 正在创建状态
    - Created: 会议已经被创建，并正在召开
    - Destroyed: 会议已经关闭
  [N].language
    string    会议通知短信或邮件的语言。默认中文。
    * zh-CN：中文
    * en-US：英文
  [N].accessNumber
    string    会议接入的SIP号码。
  [N].passwordEntry.[N].conferenceRole
    string    会议角色。
    - chair: 会议主持人
    - general: 普通与会者
  [N].passwordEntry.[N].password
    string    会议中角色的密码（明文）。
  [N].userUUID
    string    会议预订者的用户UUID。
  [N].scheduserName
    string    会议预订者名称。
  [N].conferenceType
    integer    会议类型。
    - 0: 普通会议
    - 2: 周期性会议
  [N].confType
    string    会议类型。
    - FUTURE：将来开始的会议（创建时）
    - IMMEDIATELY：立即开始的会议（创建时）
    - CYCLE：周期会议
  [N].cycleParams.startDate
    string    周期会议的开始日期，格式：YYYY-MM-DD。
    开始日期不能早于当前日期。
    > 日期是timeZoneID指定的时区的日期，非UTC时间的日期。
  [N].cycleParams.endDate
    string    周期会议的结束日期，格式：YYYY-MM-DD。
    开始日期和结束日期间的时间间隔最长不能超过1年。开始日期和结束日期之间最多允许50个子会议，若超过50个子会议，会自动调整结束日期。
    > 日期是timeZoneID指定的时区的日期，非UTC时间的日期。
  [N].cycleParams.cycle
    string    周期类型。
    - Day: 天
    - Week: 星期
    - Month: 月
  [N].cycleParams.interval
    integer    子会议间隔。
    - cycle选择了Day，表示每几天召开一次，取值范围[1,15]
    - cycle选择了Week，表示每几周召开一次，取值范围[1,5]
    - cycle选择了Month，Interval表示隔几月，取值范围[1,3]
  [N].cycleParams.point.[N]
    array<integer>    周期内的会议召开点。仅当按周和月时有效。
    - cycle选择了Week，point中填入了两个元素1和3，则表示每个周一和周三召开会议，0表示周日
    - cycle选择了Month，point中填入了12和20则表示每个月的12号和20号召开会议，取值范围为[1,31]，若当月没有该值，则为月末
  [N].cycleParams.preRemindDays
    integer    提前通知天数。所有与会者在每个子会议开始前N天收到会议通知。取值范围[0,30]。
    默认值是1。
  [N].isAutoMute
    integer    是否入会自动静音。
    - 0: 不自动静音
    - 1: 自动静音
  [N].isAutoRecord
    integer    是否自动开启云录制。
    - 0: 不自动启动
    - 1: 自动启动
  [N].chairJoinUri
    string    主持人会议链接地址。
  [N].guestJoinUri
    string    普通与会者会议链接地址。
  [N].audienceJoinUri
    string    网络研讨会观众会议链接地址。
  [N].recordType
    integer    录播类型。
    - 0: 禁用
    - 1: 直播
    - 2: 录播
    - 3: 直播+录播
  [N].auxAddress
    string    辅流直播推流地址。
  [N].liveAddress
    string    主流直播推流地址。
  [N].recordAuxStream
    integer    是否录制辅流。
     - 0: 否
     - 1: 是
  [N].recordAuthType
    integer    观看/下载录播的鉴权方式。
     - 0: 可通过链接观看/下载
     - 1: 企业用户可观看/下载
     - 2: 与会者可观看/下载
  [N].liveUrl
    string    直播观看地址。
  [N].confConfigInfo.isSendNotify
    boolean    是否需要发送会议邮件通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
  [N].confConfigInfo.isSendSms
    boolean    是否需要发送会议短信通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
    > 只有正式商用企业才有发送会议短信通知的权限，免费企业即使isSendSms设置成true也不会发送会议短信通知。
  [N].confConfigInfo.isSendCalendar
    boolean    是否需要发送会议邮件日历通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
  [N].confConfigInfo.isAutoMute
    boolean    来宾入会,软终端是否自动静音。默认值由企业级配置决定。
    - true: 自动静音
    - false: 不自动静音
  [N].confConfigInfo.isHardTerminalAutoMute
    boolean    来宾入会,硬终端是否自动静音。默认值由企业级配置决定。
    - true: 自动静音
    - false: 不自动静音
  [N].confConfigInfo.isGuestFreePwd
    boolean    是否来宾免密。
    - true: 免密
    - false: 需要密码
    > 仅随机会议ID的会议生效。
  [N].confConfigInfo.callInRestriction
    integer    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  [N].confConfigInfo.allowGuestStartConf
    boolean    是否允许来宾启动会议。
    - true: 允许来宾启动会议
    - false: 禁止来宾启动会议
    > 仅随机会议ID的会议生效。
  [N].confConfigInfo.guestPwd
    string    来宾密码（4-16位长度的纯数字）。
  [N].confConfigInfo.vmrIDType
    integer    云会议室的会议ID模式。
    * 0：固定会议ID
    * 1：随机会议ID
  [N].confConfigInfo.prolongLength
    integer    自动延长会议时长（取值范围0-60）。
    * 0：表示会议到点自动结束，不延长会议
    * 其他：表示自动延长的时长
    > * 自动结束会议是按照会议时长计算。比如预定的会议是9:00开始11:00结束，会议时长2个小时，如果与会者8:00就加入会议了，那会议在10:00就会自动结束
    > * 设置成其他值时，只要会中还有与会者，会议自动多次延长
  [N].confConfigInfo.enableWaitingRoom
    boolean    开启或者关闭等候室。
    * true：开启
    * false：不开启
  [N].confConfigInfo.isHostCameraOn
    boolean    主持人入会是否开启摄像头。
    * true：开启
    * false：不开启
  [N].confConfigInfo.isGuestCameraOn
    boolean    来宾入会是否开启摄像头。
    * true：开启
    * false：不开启
  [N].vmrFlag
    integer    是否使用云会议室或个人会议ID召开预约会议。
    - 0: 不使用云会议室或个人会议ID
    - 1: 使用云会议室或个人会议ID
  [N].isHasRecordFile
    boolean    是否有会议录制文件。仅历史会议查询时返回。
    - true: 有录制文件
    - false: 没有录制文件
  [N].vmrConferenceID
    string    云会议室会议ID或个人会议ID，如果vmrFlag为"1"，则该字段不为空。
  [N].confUUID
    string    会议的UUID。
    > * 只有创建立即开始的会议才返回UUID，如果是预约未来的会议，不会返回UUID
    > * 可以通过[[查询历史会议列表](https://support.huaweicloud.com/api-meeting/meeting_21_0051.html)](tag:hws)[[查询历史会议列表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0051.html)](tag:hk)获取历史会议的UUID
  [N].partAttendeeInfo.[N].name
    string    与会者名称。
  [N].partAttendeeInfo.[N].phone
    string    号码。SIP号码或者手机号码。
  [N].partAttendeeInfo.[N].phone2
    string    预留字段，取值类型同参数“phone”。
  [N].partAttendeeInfo.[N].phone3
    string    预留字段，取值类型同参数“phone”。
  [N].partAttendeeInfo.[N].type
    string    终端类型，类型枚举如下：
    * normal：软终端
    * terminal：硬终端
    * outside：外部与会人
    * mobile：用户手机号码
    * ideahub：ideahub
    * board: 电子白板（SmartRooms）。含Maxhub、海信大屏、IdeaHub B2hwvision：华为智慧屏TV
  [N].partAttendeeInfo.[N].role
    integer    用户入会时是否需要自动静音 。默认不静音。
    * 0： 不需要静音
    * 1： 需要静音
  [N].partAttendeeInfo.[N].isMute
    integer    用户入会时是否需要自动静音。默认不静音。
    * 0: 不需要静音。
    * 1: 需要静音。
  [N].terminlCount
    integer    硬终端个数，如IdeaHub，TE30等。
  [N].normalCount
    integer    软终端个数，如PC端、手机端App等。
  [N].deptName
    string    会议预定者的企业名称。
  [N].vmrID
    string    云会议室的ID。
  [N].role
    string    与会者角色。
    * chair ：主持人
    * general ：来宾
    * audience ： 观众
    > * 仅在查询会议详情时返回
    > * 返回查询者本身的角色
  [N].webinar
    boolean    是否是网络研讨会。
  [N].onlineAttendeeAmount
    integer    当前在线与会人数。包含被邀入会和主动入会的与会者。
    > 仅在“[[查询在线会议列表](https://support.huaweicloud.com/api-meeting/meeting_21_0025.html)](tag:hws)[[查询在线会议列表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0025.html)](tag:hk)”接口中返回。
  [N].multiStreamFlag
    integer    标识是否为多流视频会议。
    * 1：多流会议
  [N].confMode
    string    会议类型模型。
    * COMMON：MCU会议
    * RTC：MMR会议
  [N].scheduleVmr
    boolean    VMR预约记录。
    true: VMR预约记录
    false：普通会议
    > 该参数将废弃，请勿使用。
  [N].concurrentParticipants
    integer    会议最大与会人数。默认值0。
    * 0：无限制
    * 大于0：会议最大与会人数
  [N].supportSimultaneousInterpretation
    boolean    会议是否支持同声传译。默认值false。
    * true:支持
    * false:不支持
  [N].picDisplay.manualSet
    integer    是否为手工设置多画面。
    * 0 ：系统自动多画面
    * 1 ：手工设置多画面
  [N].picDisplay.imageType
    string    画面类型。取值范围:
    * Single: 单画面
    * Two: 二画面
    * Three: 三画面， Three-2: 三画面-2， Three-3: 三画面-3， Three-4: 三画面-4
    * Four: 四画面， Four-2: 四画面-2， Four-3: 四画面-3
    * Five: 五画面， Five-2: 五画面-2
    * Six: 六画面， Six-2: 六画面-2， Six-3: 六画面-3， Six-4: 六画面-4， Six-5: 六画面-5
    * Seven: 七画面， Seven-2: 七画面-2， Seven-3: 七画面-3， Seven-4: 七画面-4
    * Eight: 八画面， Eight-2: 八画面-2， Eight-3: 八画面-3， Eight-4: 八画面-4
    * Nine: 九画面
    * Ten: 十画面， Ten-2: 十画面-2， Ten-3: 十画面-3， Ten-4: 十画面-4， Ten-5: 十画面-5， Ten-6: 十画面-6
    * Thirteen: 十三画面， Thirteen-2: 十三画面-2， Thirteen-3: 十三画面-3，Thirteen-4: 十三画面-4， Thirteen-5: 十三画面-5， ThirteenR: 十三画面R， ThirteenM: 十三画面M
    * Sixteen: 十六画面
    * Seventeen: 十七画面
    * Twenty-Five: 二十五画面
    * Custom: 自定义多画面（当前不支持）
  [N].picDisplay.subscriberInPics.[N].index
    integer    多画面中每个画面的编号，编号从1开始。
  [N].picDisplay.subscriberInPics.[N].id.[N]
    array<string>    每个画面中的与会者SIP号码。SIP号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)获取。
  [N].picDisplay.subscriberInPics.[N].share
    integer    是否为辅流。
    * 0： 不是辅流
    * 1： 是辅流
  [N].picDisplay.switchTime
    integer    表示轮询间隔，单位：秒。当同一个子画面中包含有多个视频源时，此参数有效。
  [N].picDisplay.picLayoutInfo.x
    integer    横向小格子数。
  [N].picDisplay.picLayoutInfo.y
    integer    纵向小格子数。
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].id
    integer    多画面信息。
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].left
    integer    子画面从左到右的索引。
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].top
    integer    子画面从上到下的索引。
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].xSize
    integer    子画面横向尺寸。
  [N].picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].ySize
    integer    子画面横向尺寸。
  [N].subConfs.[N].cycleSubConfID
    string    子会议UUID。
  [N].subConfs.[N].conferenceID
    string    会议ID。
  [N].subConfs.[N].mediaType
    string    会议的媒体类型。
    * Voice：语音
    * Video：标清视频
    * HDVideo：高清视频
    * Data：数据
  [N].subConfs.[N].startTime
    string    会议起始时间(格式：YYYY-MM-DD HH:MM)。
  [N].subConfs.[N].endTime
    string    会议结束时间(格式：YYYY-MM-DD HH:MM)。
  [N].subConfs.[N].isAutoRecord
    integer    是否自动开启云录制。
    - 0: 不自动启动
    - 1: 自动启动
  [N].subConfs.[N].confConfigInfo.callInRestriction
    integer    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  [N].subConfs.[N].confConfigInfo.audienceCallInRestriction
    integer    允许加入网络研讨会的观众范围。
    - 0：所有用户
    - 2：企业内用户和被邀请用户
  [N].subConfs.[N].confConfigInfo.allowGuestStartConf
    boolean    是否允许来宾启动会议。
    - false:禁止来宾启动会议
    - true：允许来宾启动会议
    > 仅随机会议ID的会议生效。
  [N].subConfs.[N].confConfigInfo.enableWaitingRoom
    boolean    是否启用等候室。
  [N].subConfs.[N].confConfigInfo.showAudienceCountInfo.showAudienceMode
    integer    观众显示策略。
    * 0：不显示
    * 1：倍增显示与会人数。基于实时与会人数或累计与会人次（假设为N），可以再进行倍增设置。支持设置倍增倍数X和基础人数Y，设置后，显示的人数为：N*X+Y
  [N].subConfs.[N].confConfigInfo.showAudienceCountInfo.baseAudienceCount
    integer    基础人数。范围是0~10000。
  [N].subConfs.[N].confConfigInfo.showAudienceCountInfo.multiple
    number    倍增倍数。范围是1~10, 支持设置到小数点后1位。
  [N].subConfs.[N].recordAuthType
    integer    观看/下载录播的鉴权方式。
    - 0: 可通过链接观看/下载
    - 1: 企业用户可观看/下载
    - 2: 与会者可观看/下载
  [N].subConfs.[N].description
    string    会议描述。长度限制为200个字符。
  [N].cycleSubConfID
    string    第一个周期子会议的UUID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "accessNumber": "+991117",
    "autoSimultaneousInterpretation": true,
    "chairJoinUri": "https://100.95.188.184:443/#/j/987495910/1c7b5fecd508f38a658342016eddec8e0a06a18756504990",
    "confConfigInfo": {
      "allowGuestStartConf": true,
      "audienceCallInRestriction": 0,
      "callInRestriction": 0,
      "dispatchMode": "AUTO_DISPATCH",
      "enableWaitingRoom": false,
      "inviteMode": "AUTO_INVITE",
      "isAutoMute": false,
      "isGuestFreePwd": false,
      "isHardTerminalAutoMute": false,
      "isSendCalendar": true,
      "isSendNotify": true,
      "isSendSms": true,
      "prolongLength": 15,
      "vmrIDType": 1
    },
    "confMode": "RTC",
    "confType": "CYCLE",
    "conferenceID": "987495910",
    "conferenceState": "Schedule",
    "conferenceType": 2,
    "cycleParams": {
      "cycle": "Day",
      "cycleCount": 0,
      "endDate": "2021-09-02",
      "interval": 1,
      "point": null,
      "preRemindDays": 1,
      "startDate": "2021-08-31"
    },
    "deptName": "苏州分部",
    "endTime": "2021-08-31 05:00",
    "guestJoinUri": "https://100.95.188.184:443/#/j/987495910/eba008cf9514b1d4099c02646ad166e4276611bf988c935f",
    "isAutoMute": 0,
    "isAutoRecord": 0,
    "isHasRecordFile": false,
    "language": "zh-CN",
    "mediaTypes": "Data,Voice,HDVideo",
    "multiStreamFlag": 1,
    "normalCount": 1,
    "partAttendeeInfo": [
      {
        "hidePhone": false,
        "isMute": 0,
        "isNotOverlayPidName": false,
        "name": "苏州分部",
        "phone": "+991116006724",
        "role": 0,
        "stickyThread": 0,
        "stickyThreadPriority": 0,
        "type": "normal"
      }
    ],
    "passwordEntry": [
      {
        "conferenceRole": "chair",
        "password": "311588"
      },
      {
        "conferenceRole": "general",
        "password": "926705"
      }
    ],
    "recordAuxStream": 1,
    "recordType": 2,
    "scheduleVmr": false,
    "scheduserName": "王先生",
    "size": 1,
    "startTime": "2021-08-31 03:00",
    "subConfs": [
      {
        "confConfigInfo": {
          "allowGuestStartConf": true,
          "audienceCallInRestriction": 0,
          "callInRestriction": 0,
          "enableWaitingRoom": false
        },
        "conferenceID": "987495910",
        "cycleSubConfID": "04eb5acd0a0511ec8546359413178027",
        "endTime": "2021-08-31 05:00",
        "isAutoRecord": 0,
        "mediaType": "Data,Voice,HDVideo",
        "recordAuthType": 2,
        "startTime": "2021-08-31 03:00"
      },
      {
        "confConfigInfo": {
          "allowGuestStartConf": true,
          "audienceCallInRestriction": 0,
          "callInRestriction": 0,
          "enableWaitingRoom": false
        },
        "conferenceID": "987495910",
        "cycleSubConfID": "04eb5ace0a0511ec854667fcfbf3d9a9",
        "endTime": "2021-09-01 05:00",
        "isAutoRecord": 0,
        "mediaType": "Data,Voice,HDVideo",
        "recordAuthType": 2,
        "startTime": "2021-09-01 03:00"
      },
      {
        "confConfigInfo": {
          "allowGuestStartConf": true,
          "audienceCallInRestriction": 0,
          "callInRestriction": 0,
          "enableWaitingRoom": false
        },
        "conferenceID": "987495910",
        "cycleSubConfID": "04eb5acf0a0511ec8546af67b885435e",
        "endTime": "2021-09-02 05:00",
        "isAutoRecord": 0,
        "mediaType": "Data,Voice,HDVideo",
        "recordAuthType": 2,
        "startTime": "2021-09-02 03:00"
      }
    ],
    "subject": "周期会议内部总结",
    "supportSimultaneousInterpretation": false,
    "terminlCount": 0,
    "timeZoneID": "56",
    "userUUID": "fe235be7aa6045b98a33f27b365cbca9",
    "vmrFlag": 0,
    "webinar": false
  }
]
```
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
