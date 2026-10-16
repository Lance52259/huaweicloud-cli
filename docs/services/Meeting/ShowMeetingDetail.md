# ShowMeetingDetail

查询偏移量
* 管理员可以查询管理权限域内所有会议的详情，普通用户仅能查询自己创建或者需要参加的会议详情。
* 只能查询尚未结束的会议（既正在召开的会议和已预约还未召开的会议）。如果需要查询历史会议列详情，请参考[[查询历史会议详情](https://support.huaweicloud.com/api-meeting/meeting_21_0052.html)](tag:hws)[[查询历史会议详情](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0052.html)](tag:hk)。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/confDetail`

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
  --X-Query-Type
    optional    string    header    当X-Type为2时，有效。默认为0。
    - 0: 查询与会人
    - 1: 查询终端
  --X-Site-Id
    optional    string    header    用于区分到哪个HCSO站点鉴权。
    > 该参数将废弃，请勿使用。
  --X-Type
    optional    string    header    默认值为0。
    - 0: 不区分终端和与会人
    - 1: 分页查询区分终端和与会人，结果合并返回
    - 2: 单独查询终端和与会人，结果单独返回
  --conferenceID
    required    string    query    会议ID。
    > 创建会议时返回的conferenceID。不是vmrConferenceID。
  --limit
    optional    integer    query    查询数量。默认值20。
  --offset
    optional    integer    query    查询偏移量。默认为0。针对PageParticipant 中的与会者分页。
  --searchKey
    optional    string    query    查询条件。长度限制为1-128个字符。
  --userUUID
    optional    string    query    用户的UUID。
    > 该参数将废弃，请勿使用。
```

## 请求示例

1. 执行 `hcloud Meeting ShowMeetingDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ShowMeetingDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "conferenceID": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "userUUID": "value"
  }
}
```

```bash
hcloud Meeting ShowMeetingDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  conferenceData.conferenceID
    string    会议ID。
  conferenceData.subject
    string    会议主题。
  conferenceData.size
    integer    会议预约时添加的会议者数量。
  conferenceData.timeZoneID
    string    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
  conferenceData.startTime
    string    会议起始时间 (YYYY-MM-DD HH:MM )。
  conferenceData.endTime
    string    会议结束时间 (YYYY-MM-DD HH:MM )。
  conferenceData.mediaTypes
    string    会议的媒体类型。
    由1个或多个枚举String组成，多个枚举时，每个枚举值之间通过”,”逗号分隔。
    - Voice: 语音
    - Video: 标清视频
    - HDVideo: 高清视频
    - Data: 数据
  conferenceData.conferenceState
    string    会议状态。
    - Schedule: 预定状态
    - Creating: 正在创建状态
    - Created: 会议已经被创建，并正在召开
    - Destroyed: 会议已经关闭
  conferenceData.language
    string    会议通知短信或邮件的语言。默认中文。
    * zh-CN：中文
    * en-US：英文
  conferenceData.accessNumber
    string    会议接入的SIP号码。
  conferenceData.passwordEntry.[N].conferenceRole
    string    会议角色。
    - chair: 会议主持人
    - general: 普通与会者
  conferenceData.passwordEntry.[N].password
    string    会议中角色的密码（明文）。
  conferenceData.userUUID
    string    会议预订者的用户UUID。
  conferenceData.scheduserName
    string    会议预订者名称。
  conferenceData.conferenceType
    integer    会议类型。
    - 0: 普通会议
    - 2: 周期性会议
  conferenceData.confType
    string    会议类型。
    - FUTURE：将来开始的会议（创建时）
    - IMMEDIATELY：立即开始的会议（创建时）
    - CYCLE：周期会议
  conferenceData.cycleParams.startDate
    string    周期会议的开始日期，格式：YYYY-MM-DD。
    开始日期不能早于当前日期。
    > 日期是timeZoneID指定的时区的日期，非UTC时间的日期。
  conferenceData.cycleParams.endDate
    string    周期会议的结束日期，格式：YYYY-MM-DD。
    开始日期和结束日期间的时间间隔最长不能超过1年。开始日期和结束日期之间最多允许50个子会议，若超过50个子会议，会自动调整结束日期。
    > 日期是timeZoneID指定的时区的日期，非UTC时间的日期。
  conferenceData.cycleParams.cycle
    string    周期类型。
    - Day: 天
    - Week: 星期
    - Month: 月
  conferenceData.cycleParams.interval
    integer    子会议间隔。
    - cycle选择了Day，表示每几天召开一次，取值范围[1,15]
    - cycle选择了Week，表示每几周召开一次，取值范围[1,5]
    - cycle选择了Month，Interval表示隔几月，取值范围[1,3]
  conferenceData.cycleParams.point.[N]
    array<integer>    周期内的会议召开点。仅当按周和月时有效。
    - cycle选择了Week，point中填入了两个元素1和3，则表示每个周一和周三召开会议，0表示周日
    - cycle选择了Month，point中填入了12和20则表示每个月的12号和20号召开会议，取值范围为[1,31]，若当月没有该值，则为月末
  conferenceData.cycleParams.preRemindDays
    integer    提前通知天数。所有与会者在每个子会议开始前N天收到会议通知。取值范围[0,30]。
    默认值是1。
  conferenceData.isAutoMute
    integer    是否入会自动静音。
    - 0: 不自动静音
    - 1: 自动静音
  conferenceData.isAutoRecord
    integer    是否自动开启云录制。
    - 0: 不自动启动
    - 1: 自动启动
  conferenceData.chairJoinUri
    string    主持人会议链接地址。
  conferenceData.guestJoinUri
    string    普通与会者会议链接地址。
  conferenceData.audienceJoinUri
    string    网络研讨会观众会议链接地址。
  conferenceData.recordType
    integer    录播类型。
    - 0: 禁用
    - 1: 直播
    - 2: 录播
    - 3: 直播+录播
  conferenceData.auxAddress
    string    辅流直播推流地址。
  conferenceData.liveAddress
    string    主流直播推流地址。
  conferenceData.recordAuxStream
    integer    是否录制辅流。
     - 0: 否
     - 1: 是
  conferenceData.recordAuthType
    integer    观看/下载录播的鉴权方式。
     - 0: 可通过链接观看/下载
     - 1: 企业用户可观看/下载
     - 2: 与会者可观看/下载
  conferenceData.liveUrl
    string    直播观看地址。
  conferenceData.confConfigInfo.isSendNotify
    boolean    是否需要发送会议邮件通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
  conferenceData.confConfigInfo.isSendSms
    boolean    是否需要发送会议短信通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
    > 只有正式商用企业才有发送会议短信通知的权限，免费企业即使isSendSms设置成true也不会发送会议短信通知。
  conferenceData.confConfigInfo.isSendCalendar
    boolean    是否需要发送会议邮件日历通知。默认值由企业级配置决定。
    - true: 需要
    - false: 不需要
  conferenceData.confConfigInfo.isAutoMute
    boolean    来宾入会,软终端是否自动静音。默认值由企业级配置决定。
    - true: 自动静音
    - false: 不自动静音
  conferenceData.confConfigInfo.isHardTerminalAutoMute
    boolean    来宾入会,硬终端是否自动静音。默认值由企业级配置决定。
    - true: 自动静音
    - false: 不自动静音
  conferenceData.confConfigInfo.isGuestFreePwd
    boolean    是否来宾免密。
    - true: 免密
    - false: 需要密码
    > 仅随机会议ID的会议生效。
  conferenceData.confConfigInfo.callInRestriction
    integer    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  conferenceData.confConfigInfo.allowGuestStartConf
    boolean    是否允许来宾启动会议。
    - true: 允许来宾启动会议
    - false: 禁止来宾启动会议
    > 仅随机会议ID的会议生效。
  conferenceData.confConfigInfo.guestPwd
    string    来宾密码（4-16位长度的纯数字）。
  conferenceData.confConfigInfo.vmrIDType
    integer    云会议室的会议ID模式。
    * 0：固定会议ID
    * 1：随机会议ID
  conferenceData.confConfigInfo.prolongLength
    integer    自动延长会议时长（取值范围0-60）。
    * 0：表示会议到点自动结束，不延长会议
    * 其他：表示自动延长的时长
    > * 自动结束会议是按照会议时长计算。比如预定的会议是9:00开始11:00结束，会议时长2个小时，如果与会者8:00就加入会议了，那会议在10:00就会自动结束
    > * 设置成其他值时，只要会中还有与会者，会议自动多次延长
  conferenceData.confConfigInfo.enableWaitingRoom
    boolean    开启或者关闭等候室。
    * true：开启
    * false：不开启
  conferenceData.confConfigInfo.isHostCameraOn
    boolean    主持人入会是否开启摄像头。
    * true：开启
    * false：不开启
  conferenceData.confConfigInfo.isGuestCameraOn
    boolean    来宾入会是否开启摄像头。
    * true：开启
    * false：不开启
  conferenceData.vmrFlag
    integer    是否使用云会议室或个人会议ID召开预约会议。
    - 0: 不使用云会议室或个人会议ID
    - 1: 使用云会议室或个人会议ID
  conferenceData.isHasRecordFile
    boolean    是否有会议录制文件。仅历史会议查询时返回。
    - true: 有录制文件
    - false: 没有录制文件
  conferenceData.vmrConferenceID
    string    云会议室会议ID或个人会议ID，如果vmrFlag为"1"，则该字段不为空。
  conferenceData.confUUID
    string    会议的UUID。
    > * 只有创建立即开始的会议才返回UUID，如果是预约未来的会议，不会返回UUID
    > * 可以通过[[查询历史会议列表](https://support.huaweicloud.com/api-meeting/meeting_21_0051.html)](tag:hws)[[查询历史会议列表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0051.html)](tag:hk)获取历史会议的UUID
  conferenceData.partAttendeeInfo.[N].name
    string    与会者名称。
  conferenceData.partAttendeeInfo.[N].phone
    string    号码。SIP号码或者手机号码。
  conferenceData.partAttendeeInfo.[N].phone2
    string    预留字段，取值类型同参数“phone”。
  conferenceData.partAttendeeInfo.[N].phone3
    string    预留字段，取值类型同参数“phone”。
  conferenceData.partAttendeeInfo.[N].type
    string    终端类型，类型枚举如下：
    * normal：软终端
    * terminal：硬终端
    * outside：外部与会人
    * mobile：用户手机号码
    * ideahub：ideahub
    * board: 电子白板（SmartRooms）。含Maxhub、海信大屏、IdeaHub B2hwvision：华为智慧屏TV
  conferenceData.partAttendeeInfo.[N].role
    integer    用户入会时是否需要自动静音 。默认不静音。
    * 0： 不需要静音
    * 1： 需要静音
  conferenceData.partAttendeeInfo.[N].isMute
    integer    用户入会时是否需要自动静音。默认不静音。
    * 0: 不需要静音。
    * 1: 需要静音。
  conferenceData.terminlCount
    integer    硬终端个数，如IdeaHub，TE30等。
  conferenceData.normalCount
    integer    软终端个数，如PC端、手机端App等。
  conferenceData.deptName
    string    会议预定者的企业名称。
  conferenceData.vmrID
    string    云会议室的ID。
  conferenceData.role
    string    与会者角色。
    * chair ：主持人
    * general ：来宾
    * audience ： 观众
    > * 仅在查询会议详情时返回
    > * 返回查询者本身的角色
  conferenceData.webinar
    boolean    是否是网络研讨会。
  conferenceData.onlineAttendeeAmount
    integer    当前在线与会人数。包含被邀入会和主动入会的与会者。
    > 仅在“[[查询在线会议列表](https://support.huaweicloud.com/api-meeting/meeting_21_0025.html)](tag:hws)[[查询在线会议列表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0025.html)](tag:hk)”接口中返回。
  conferenceData.multiStreamFlag
    integer    标识是否为多流视频会议。
    * 1：多流会议
  conferenceData.confMode
    string    会议类型模型。
    * COMMON：MCU会议
    * RTC：MMR会议
  conferenceData.scheduleVmr
    boolean    VMR预约记录。
    true: VMR预约记录
    false：普通会议
    > 该参数将废弃，请勿使用。
  conferenceData.concurrentParticipants
    integer    会议最大与会人数。默认值0。
    * 0：无限制
    * 大于0：会议最大与会人数
  conferenceData.supportSimultaneousInterpretation
    boolean    会议是否支持同声传译。默认值false。
    * true:支持
    * false:不支持
  conferenceData.picDisplay.manualSet
    integer    是否为手工设置多画面。
    * 0 ：系统自动多画面
    * 1 ：手工设置多画面
  conferenceData.picDisplay.imageType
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
  conferenceData.picDisplay.subscriberInPics.[N].index
    integer    多画面中每个画面的编号，编号从1开始。
  conferenceData.picDisplay.subscriberInPics.[N].id.[N]
    array<string>    每个画面中的与会者SIP号码。SIP号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)获取。
  conferenceData.picDisplay.subscriberInPics.[N].share
    integer    是否为辅流。
    * 0： 不是辅流
    * 1： 是辅流
  conferenceData.picDisplay.switchTime
    integer    表示轮询间隔，单位：秒。当同一个子画面中包含有多个视频源时，此参数有效。
  conferenceData.picDisplay.picLayoutInfo.x
    integer    横向小格子数。
  conferenceData.picDisplay.picLayoutInfo.y
    integer    纵向小格子数。
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].id
    integer    多画面信息。
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].left
    integer    子画面从左到右的索引。
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].top
    integer    子画面从上到下的索引。
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].xSize
    integer    子画面横向尺寸。
  conferenceData.picDisplay.picLayoutInfo.subPicLayoutInfoList.[N].ySize
    integer    子画面横向尺寸。
  conferenceData.subConfs.[N].cycleSubConfID
    string    子会议UUID。
  conferenceData.subConfs.[N].conferenceID
    string    会议ID。
  conferenceData.subConfs.[N].mediaType
    string    会议的媒体类型。
    * Voice：语音
    * Video：标清视频
    * HDVideo：高清视频
    * Data：数据
  conferenceData.subConfs.[N].startTime
    string    会议起始时间(格式：YYYY-MM-DD HH:MM)。
  conferenceData.subConfs.[N].endTime
    string    会议结束时间(格式：YYYY-MM-DD HH:MM)。
  conferenceData.subConfs.[N].isAutoRecord
    integer    是否自动开启云录制。
    - 0: 不自动启动
    - 1: 自动启动
  conferenceData.subConfs.[N].confConfigInfo.callInRestriction
    integer    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  conferenceData.subConfs.[N].confConfigInfo.audienceCallInRestriction
    integer    允许加入网络研讨会的观众范围。
    - 0：所有用户
    - 2：企业内用户和被邀请用户
  conferenceData.subConfs.[N].confConfigInfo.allowGuestStartConf
    boolean    是否允许来宾启动会议。
    - false:禁止来宾启动会议
    - true：允许来宾启动会议
    > 仅随机会议ID的会议生效。
  conferenceData.subConfs.[N].confConfigInfo.enableWaitingRoom
    boolean    是否启用等候室。
  conferenceData.subConfs.[N].confConfigInfo.showAudienceCountInfo.showAudienceMode
    integer    观众显示策略。
    * 0：不显示
    * 1：倍增显示与会人数。基于实时与会人数或累计与会人次（假设为N），可以再进行倍增设置。支持设置倍增倍数X和基础人数Y，设置后，显示的人数为：N*X+Y
  conferenceData.subConfs.[N].confConfigInfo.showAudienceCountInfo.baseAudienceCount
    integer    基础人数。范围是0~10000。
  conferenceData.subConfs.[N].confConfigInfo.showAudienceCountInfo.multiple
    number    倍增倍数。范围是1~10, 支持设置到小数点后1位。
  conferenceData.subConfs.[N].recordAuthType
    integer    观看/下载录播的鉴权方式。
    - 0: 可通过链接观看/下载
    - 1: 企业用户可观看/下载
    - 2: 与会者可观看/下载
  conferenceData.subConfs.[N].description
    string    会议描述。长度限制为200个字符。
  conferenceData.cycleSubConfID
    string    第一个周期子会议的UUID。
  data.data.[N].participantID
    string    与会者的号码。
  data.data.[N].name
    string    与会者的名称。
  data.data.[N].subscriberID
    string    与会者的号码（预留字段）。
  data.data.[N].role
    integer    与会者的角色。
    - 1: 会议主持人
    - 0: 普通与会者
  data.data.[N].state
    string    用户状态。目前固定返回MEETTING。
  data.data.[N].address
    string    终端所在会议室信息（预留字段）。
  data.data.[N].attendeeType
    string    与会者终端类型。
    - normal: 软终端。
    - terminal: 会议室或硬终端。
    - outside: 外部与会人。
    - mobile: 用户手机号码。
  data.data.[N].accountId
    string    预订者的帐号。
    * 如果是帐号/密码鉴权场景，表示华为云会议帐号
    * 如果是APP ID鉴权场景，表示第三方的User ID
  data.data.[N].phone2
    string    预留字段。
  data.data.[N].phone3
    string    预留字段。
  data.data.[N].email
    string    邮箱地址。
  data.data.[N].sms
    string    短信通知的手机号码。
  data.data.[N].deptName
    string    部门名称。
  data.data.[N].userUUID
    string    预订者的用户UUID。
  data.data.[N].appId
    string    App ID。参考[[App ID的申请](https://support.huaweicloud.com/devg-meeting/meeting_20_0011.html#section1)](tag:hws)[[App ID的申请](https://support.huaweicloud.com/intl/zh-cn/devg-meeting/meeting_20_0011.html#section1)](tag:hk)。
  data.data.[N].isAutoInvite
    integer    会议开始时是否自动邀请该与会者。默认值由企业级配置决定。
    * 0： 不自动邀请
    * 1： 自动邀请
  data.data.[N].isNotOverlayPidName
    boolean    是否不叠加会场名（VDC场景下适用）。
  data.offset
    integer    查询偏移量。
  data.limit
    integer    每页的记录数。
  data.count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conferenceData": {
    "accessNumber": "+991117",
    "chairJoinUri": "https://bmeeting.huaweicloud.com/#/j/914691239/477372392954944000000000000000000000000000000000",
    "confConfigInfo": {
      "inviteMode": "AUTO_INVITE",
      "isAutoMute": "false",
      "isGuestFreePwd": "true",
      "isSendCalendar": "false",
      "isSendNotify": "false",
      "isSendSms": "false",
      "prolongLength": 15
    },
    "confType": "FUTURE",
    "confUUID": "870517df591311eaa7cd659f3b7af64a",
    "conferenceID": "914691239",
    "conferenceState": "Schedule",
    "conferenceType": 0,
    "deptName": "企业协同云服务项目群",
    "endTime": "2020-02-28 09:30",
    "guestJoinUri": "https://bmeeting.huaweicloud.com/#/j/914691239",
    "isAutoMute": 1,
    "isAutoRecord": 0,
    "language": "zh-CN",
    "mediaTypes": "Data,Voice,HDVideo",
    "normalCount": 2,
    "partAttendeeInfo": [
      {
        "name": "苏州分部",
        "phone": "+991116006724",
        "type": "normal"
      },
      {
        "name": "杭州分部",
        "phone": "+991116008874",
        "type": "normal"
      }
    ],
    "passwordEntry": [
      {
        "conferenceRole": "chair",
        "password": "156775"
      },
      {
        "conferenceRole": "general",
        "password": ""
      }
    ],
    "recordType": 0,
    "scheduserName": "金秘书",
    "size": 1,
    "startTime": "2020-02-28 08:30",
    "subject": "部门全员沟通会",
    "terminlCount": 0,
    "timeZoneID": "56",
    "userUUID": "ff80808167ef1edf0167f339533d05a6",
    "vmrConferenceID": "912731059",
    "vmrFlag": 1,
    "vmrID": "ff80808167ef1edf0167f339533f05a8"
  },
  "data": {
    "count": 2,
    "data": [
      {
        "attendeeType": "normal",
        "deptName": "企业协同云服务项目群",
        "name": "苏州分部",
        "participantID": "+991116006724",
        "userUUID": "ff80808167ef1edf0167f339533d05a6"
      },
      {
        "attendeeType": "normal",
        "deptName": "企业协同云服务项目群",
        "name": "杭州分部",
        "participantID": "+991116008874",
        "userUUID": "ff80808167ef1edf0167f33fb195073b"
      }
    ],
    "limit": 20,
    "offset": 0
  }
}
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
