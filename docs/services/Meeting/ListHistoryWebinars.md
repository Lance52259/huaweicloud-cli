# ListHistoryWebinars

该接口用于查询历史网络研讨会。管理员可查询企业内历史网络研讨会，非管理员可查询个人历史网络研讨会。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/wss/webinar/open/conferences/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --endTime
    optional    string    query    结束时间（UTC时间）, 格式：yyyy-MM-dd HH:mm。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --searchKey
    optional    string    query    搜索条件。支持帐号、SIP号码、名称、手机、邮箱模糊搜索。
  --sortType
    optional    string    query    查询结果排序。默认升序。
    * ASC_StartTIME：按会议开始时间升序排序
    * DSC_StartTIME：按会议开始时间降序排序
  --startTime
    optional    string    query    开始时间（UTC时间）, 格式：yyyy-MM-dd HH:mm。
```

## 请求示例

1. 执行 `hcloud Meeting ListHistoryWebinars --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ListHistoryWebinars --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "endTime": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "sortType": "value",
    "startTime": "value"
  }
}
```

```bash
hcloud Meeting ListHistoryWebinars --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    偏移量。
  limit
    integer    每页的记录数。
  count
    integer    总记录数。
  data.[N].conferenceId
    string    网络研讨会ID。
  data.[N].confUUID
    string    网络研讨会UUID。
  data.[N].subject
    string    网络研讨会主题。
  data.[N].scheduserName
    string    网络研讨会预定者名称。
  data.[N].moderator
    string    网络研讨主持人名称。
  data.[N].deptName
    string    预订人部门名称。
  data.[N].timeZoneId
    integer    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
    > * 举例：“timeZoneID”:"26"，则通过华为云会议发送的会议通知中的时间将会标记为如“2021/11/11 星期四 00:00 - 02:00 (GMT) 格林威治标准时间:都柏林, 爱丁堡, 里斯本, 伦敦”。
  data.[N].startTime
    string    网络研讨会开始时间（UTC时间），格式“yyyy-MM-dd HH:mm”。
  data.[N].duration
    integer    网络研讨会持续时长，单位分钟。
  data.[N].actualStartTime
    string    网络研讨会实际召开时间（UTC时间），格式“yyyy-MM-dd HH:mm”。
  data.[N].endTime
    string    网络研讨会结束时间（UTC时间），格式“yyyy-MM-dd HH:mm”。
  data.[N].actualDuration
    integer    网络研讨会实际时长，单位分钟。
  data.[N].attendeeCount
    integer    与会人数。
  data.[N].chairCount
    integer    主持人数。
  data.[N].guestCount
    integer    嘉宾数。
  data.[N].audienceCount
    integer    观众人数。
  data.[N].vmrId
    string    VMR ID。
  data.[N].vmrPkgAudienceParties
    integer    网络研讨会VMR最大观众数。
  data.[N].vmrPkgName
    string    网络研讨会VMR名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "data": [
    {
      "actualDuration": 121,
      "actualStartTime": "2020-12-12 09:26:44",
      "attendeeCount": 10,
      "audienceCount": 8,
      "chairCount": 1,
      "confUUID": "4c6a9aee4b4a11ebb705e9ebfd703f0f",
      "conferenceId": "924125475",
      "deptName": "测试部门",
      "duration": 120,
      "endTime": "2020-12-12 11:26:50",
      "guestCount": 1,
      "moderator": "lisi",
      "scheduserName": "zhangsan",
      "startTime": "2020-12-12 09:30:00",
      "subject": "例行网络研讨会",
      "timeZoneId": 56,
      "vmrId": "ff80808167ef1edf0167f339533f05a8",
      "vmrPkgAudienceParties": 100,
      "vmrPkgName": "100人在线的网络研讨会"
    },
    {
      "actualDuration": 71,
      "actualStartTime": "2020-12-31 08:13:41",
      "attendeeCount": 74,
      "audienceCount": 67,
      "chairCount": 2,
      "confUUID": "17ea678f4b4011ebb70597b2d82e6e7d",
      "conferenceId": "988876312",
      "deptName": "测试部门",
      "duration": 120,
      "endTime": "2020-12-31 09:23:54",
      "guestCount": 5,
      "moderator": "zhangsan",
      "scheduserName": "zhangsan",
      "startTime": "2020-12-31 08:00:00",
      "subject": "测试方法研讨会",
      "timeZoneId": 56,
      "vmrId": "ff80808167ef1edf0167f339533f05a8",
      "vmrPkgAudienceParties": 100,
      "vmrPkgName": "100人在线的网络研讨会"
    }
  ],
  "limit": 10,
  "offset": 0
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
