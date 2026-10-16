# SearchQosHistoryMeetings

该接口用于查询企业内历史会议的QoS告警。仅旗舰版企业/标准版企业的企业管理员有权限查询。可以查询最近3个月内的数据。
> 仪表盘的QoS统计功能需要申请才能开通。请联系华为销售人员，并提供华为云会议企业ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/metrics/conferences/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --endDate
    required    integer    query    查询的截止日期，Unix时间戳（单位毫秒）。
  --startDate
    required    integer    query    查询的起始日期，Unix时间戳（单位毫秒）。
  --limit
    optional    integer    query    查询的条目数量。
    * 取值：1-500，默认值为20
  --offset
    optional    integer    query    查询偏移量。
    * 取值：大于等于0，默认值为0
    * 大于等于最大条目数量，则返回最后一页的数据
  --searchKey
    optional    string    query    查询条件。会议主题、会议预约人和会议ID等可作为搜索内容。长度限制为1-512个字符。
```

## 请求示例

1. 执行 `hcloud Meeting SearchQosHistoryMeetings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchQosHistoryMeetings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "endDate": 1,
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "startDate": 1
  }
}
```

```bash
hcloud Meeting SearchQosHistoryMeetings --cli-profile=profileName --cli-jsonInput=request.json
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
    string    会议UUID。
  data.[N].conferenceID
    string    会议ID。
  data.[N].subject
    string    会议主题。
  data.[N].scheduserName
    string    会议预订者名称。
  data.[N].deptName
    string    部门名称。
  data.[N].alarm
    string    总体告警 。
    * YES：会议的音频、视频、屏幕共享、CPU任一项产生告警，总体告警就为YES
    * NO：无告警
  data.[N].audioAlarm
    string    音频告警 。
    * YES：会议中任一与会者存在音频告警，会议音频告警就为YES
    * NO：无音频告警
  data.[N].videoAlarm
    string    视频告警。
    * YES：会议中任一与会者存在视频告警，会议视频告警就为YES
    * NO：无音视频警
  data.[N].screenAlarm
    string    屏幕共享告警 YES/NO。
    * YES：会议中任一与会者存在屏幕共享告警，会议屏幕共享告警就为YES
    * NO：无屏幕共享告警
  data.[N].cpuAlarm
    string    CPU告警。
    * YES：会议中任一与会者存在CPU告警，会议CPU告警就为YES
    * NO：无CPU告警
  data.[N].timeZoneID
    string    时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
    > 举例：“timeZoneID”:"26"，则通过华为云会议发送的会议通知中的时间将会标记为如“2021/11/11 星期四 00:00 - 02:00 (GMT) 格林威治标准时间:都柏林, 爱丁堡, 里斯本, 伦敦”。
  data.[N].startTime
    integer    会议开始时间(UTC时间), Unix时间戳（单位毫秒）。
  data.[N].endTime
    integer    会议结束时间(UTC时间), Unix时间戳（单位毫秒）。
    > * 在线会议：会议召开中，endTime = 会议预计结束时间
    > * 历史会议：会议已结束，endTime = 会议实际结束时间
  data.[N].duration
    integer    会议召开时长（分钟）。
    > * 在线会议：会议召开中，duration = 0
    > * 历史会议：会议已结束，duration = 会议实际召开时间
  data.[N].participants
    integer    与会方数。
    > 同一用户多次进出会议属于不同的与会方，与会方数计算多次。
  data.[N].webinar
    boolean    是否网络研讨会。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "data": [
    {
      "alarm": "YES",
      "audioAlarm": "NO",
      "confUUID": "a3d9a31c8af211eb8075a12479434adb",
      "conferenceID": "98909587",
      "cpuAlarm": "NO",
      "deptName": "xxx部门",
      "duration": 32,
      "endTime": 1618222194202,
      "participants": 52,
      "scheduserName": "深圳分部秘书",
      "screenAlarm": "NO",
      "startTime": 1618220740926,
      "subject": "研发晨会",
      "timeZoneID": "56",
      "videoAlarm": "YES",
      "webinar": false
    },
    {
      "alarm": "NO",
      "audioAlarm": "NO",
      "confUUID": "0542c13a9f2111eba8443bce5c4a4da3",
      "conferenceID": "989030944",
      "cpuAlarm": "NO",
      "deptName": "xxx部门",
      "duration": 208,
      "endTime": 1618222294202,
      "participants": 108,
      "scheduserName": "深圳分部秘书",
      "screenAlarm": "NO",
      "startTime": 1618218740926,
      "subject": "xxx技术讨论",
      "timeZoneID": "56",
      "videoAlarm": "NO",
      "webinar": true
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
