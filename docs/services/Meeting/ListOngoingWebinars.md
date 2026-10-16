# ListOngoingWebinars

该接口用于查询正在召开的网络研讨会。管理员可查询企业内正在召开网络研讨会，非管理员可查询自己预订的正在召开的网络研讨会。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/wss/webinar/open/conferences/ongoing`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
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
```

## 请求示例

1. 执行 `hcloud Meeting ListOngoingWebinars --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ListOngoingWebinars --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "sortType": "value"
  }
}
```

```bash
hcloud Meeting ListOngoingWebinars --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].onlineAttendeeCount
    integer    实时在线人数。
  data.[N].confUUID
    string    网络研讨会UUID。
  data.[N].deptName
    string    预订人部门名称。
  data.[N].conferenceId
    string    网络研讨会ID。
  data.[N].corpId
    string    企业ID。
  data.[N].subject
    string    网络研讨会主题。
  data.[N].description
    string    网络研讨会描述。
  data.[N].startTime
    string    网络研讨会开始时间（UTC时间），格式“yyyy-MM-dd HH:mm”。
  data.[N].timeZoneId
    integer    会议通知中会议时间的时区信息。时区信息，参考[[时区映射关系](https://support.huaweicloud.com/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hws)[[时区映射关系](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)](tag:hk)。
    > * 举例：“timeZoneID”:"26"，则通过华为云会议发送的会议通知中的时间将会标记为如“2021/11/11 星期四 00:00 - 02:00 (GMT) 格林威治标准时间:都柏林, 爱丁堡, 里斯本, 伦敦”。
  data.[N].scheduserId
    string    网络研讨会预订者的用户UUID。
  data.[N].scheduserName
    string    预订者名称。
  data.[N].vmrPkgName
    string    网络研讨会VMR名称。
  data.[N].chairJoinUri
    string    主持人入会地址。
  data.[N].chairPasswd
    string    主持人密码。
  data.[N].guestJoinUri
    string    嘉宾入会地址。
  data.[N].guestPasswd
    string    嘉宾密码。
  data.[N].audienceJoinUri
    string    观众入会地址。
  data.[N].audiencePasswd
    string    观众密码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "audienceJoinUri": "https://meeting.huaweicloud.com/#/e16c87d9d7bbf47eed3164176fccdcc54bb7805e38e15dcd",
      "audiencePasswd": "333333",
      "chairJoinUri": "https://meeting.huaweicloud.com/#/5f1c9bcb4b7bc288987e9f6318bd29c57cfaeddb1e00a87c",
      "chairPasswd": "111111",
      "confUUID": "000364dee873491c802650b006a5b1ab",
      "conferenceId": "924125475",
      "corpId": "123456789",
      "deptName": "",
      "description": "例行网络研讨会",
      "guestJoinUri": "https://meeting.huaweicloud.com/#/c450585791e5ededbf7943ac6936d87695be07d073fe5125",
      "guestPasswd": "222222",
      "onlineAttendeeCount": 15,
      "scheduserId": "00063ba95c5d4607a2e78bc5a63a8eca",
      "scheduserName": "zhangsan",
      "startTime": "2020-12-12 09:30",
      "subject": "例行网络研讨会",
      "timeZoneId": 56,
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
