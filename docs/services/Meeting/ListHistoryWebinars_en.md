# ListHistoryWebinars

查询历史召开的网络研讨会列表，企业管理员可查询企业内所有历史召开的网络研讨会，普通账号查询自己历史召开的网络研讨会

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/wss/webinar/open/conferences/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --endTime
    optional    string    query    结束时间, 格式：yyyy-MM-dd HH:mm。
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
  --startTime
    optional    string    query    开始时间, 格式：yyyy-MM-dd HH:mm。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ListHistoryWebinars --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ListHistoryWebinars --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ListHistoryWebinars --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].conferenceId
    string    Meeting ID.
  data.[N].confUUID
    string    会议UUID
  data.[N].subject
    string    主题
  data.[N].scheduserName
    string    会议订阅者
  data.[N].moderator
    string    会议主持人
  data.[N].deptName
    string    部门名称
  data.[N].timeZoneId
    integer    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
  data.[N].startTime
    string    会议预约时间
  data.[N].duration
    integer    预约会议时长，单位分钟
  data.[N].actualStartTime
    string    会议开始时间
  data.[N].endTime
    string    会议结束时间
  data.[N].actualDuration
    integer    实际会议时长，单位分钟
  data.[N].attendeeCount
    integer    与会人数
  data.[N].chairCount
    integer    主持人人数
  data.[N].guestCount
    integer    嘉宾人数
  data.[N].audienceCount
    integer    观众人数
  data.[N].vmrId
    string    VMR ID
  data.[N].vmrPkgAudienceParties
    integer    VMR资源规格-最大观众数
  data.[N].vmrPkgName
    string    网络研讨会资源名
```

## Output Examples

### Successful response example (HTTP 200)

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
      "subject": "Discussion on test methods",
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
