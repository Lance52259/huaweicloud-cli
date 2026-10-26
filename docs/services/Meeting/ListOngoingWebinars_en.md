# ListOngoingWebinars

查询正在召开的网络研讨会列表：企业管理员可查询企业内所有正在召开的网络研讨会，普通账号查询自己正在召开的网络研讨会

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/wss/webinar/open/conferences/ongoing`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
    Default value: 0.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by account, name, mobile number, and email address is supported.
  --sortType
    optional    string    query    ASC_StartTIME：按会议开始时间升序排序。DSC_StartTIME：按会议开始时间降序排序
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ListOngoingWebinars --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ListOngoingWebinars --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ListOngoingWebinars --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    偏移量。
  limit
    integer    查询个数。
  count
    integer    总记录数
  data.[N].onlineAttendeeCount
    integer    实时在线人数
  data.[N].confUUID
    string    会议UUID
  data.[N].deptName
    string    预订人部门
  data.[N].conferenceId
    string    Meeting ID.
  data.[N].corpId
    string    Enterprise ID.
  data.[N].subject
    string    主题
  data.[N].description
    string    描述
  data.[N].startTime
    string    会议召开时间
  data.[N].timeZoneId
    integer    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  data.[N].scheduserId
    string    会议预订者ID
  data.[N].scheduserName
    string    会议预订者帐号名称。长度最大限制为96个字符。
  data.[N].vmrPkgName
    string    网络研讨会资源名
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

## Output Examples

### Successful response example (HTTP 200)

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
