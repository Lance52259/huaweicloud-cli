# SearchQosHistoryMeetings

* This API is used to query QoS of historical meetings under an enterprise.
* You can query data of the past three months by time range.
* Permission role = Premium/Standard edition enterprise + Administrator

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/metrics/conferences/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --endDate
    required    integer    query    End date of the query. The value is a Unix timestamp, in milliseconds.
  --startDate
    required    integer    query    Start date of the query. The value is a Unix timestamp, in milliseconds.
  --limit
    optional    integer    query    Number of records to be queried.
    * Value range: 1 to 500. The default value is 20.
  --offset
    optional    integer    query    Query offset.
    * The value is greater than or equal to 0.
    * If the value is greater than or equal to the maximum number of records, the data on the last page is returned.
    The default value is 0.
  --searchKey
    optional    string    query    The meeting topic, scheduler, and meeting ID can be used as keywords for fuzzy match. The value contains up to 512 bytes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchQosHistoryMeetings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchQosHistoryMeetings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchQosHistoryMeetings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records.
  limit
    integer    Number of queried records.
  offset
    integer    Query offset.
  data.[N].confUUID
    string    Meeting UUID.
  data.[N].conferenceID
    string    Meeting ID.
  data.[N].subject
    string    Meeting topic.
  data.[N].scheduserName
    string    Name of the meeting scheduler.
  data.[N].deptName
    string    Department name.
  data.[N].alarm
    string    Overall alarm. Values: YES and NO.
    > If any audio, video, screen sharing, and CPU alarm is generated, the value of this parameter is YES.
  data.[N].audioAlarm
    string    Audio alarm. The options are YES and NO.
    > If any participant in the meeting has an audio alarm, the value of this parameter is YES.
  data.[N].videoAlarm
    string    Video alarm. Values: YES and NO.
    > If any participant in the meeting has a video alarm, the value of this parameter is YES.
  data.[N].screenAlarm
    string    Screen sharing alarm. The options are YES and NO.
    > If any participant in the meeting has a screen sharing alarm, the value of this parameter is YES.
  data.[N].cpuAlarm
    string    CPU alarm. Values: YES and NO.
    > If any participant in the meeting has a CPU alarm, the value of this parameter is YES.
  data.[N].timeZoneID
    string    Meeting time zone in meeting notifications. For details, see [[Time zone mapping](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0110.html#ZH-CN_TOPIC_0212714472__table137407441463)].
    > For example, if timeZoneID is set to 26, the time in the meeting notification sent by Huawei Cloud Meeting is Tue, Nov 11, 2021 00:00 - 02:00 (GMT) Greenwich Mean Time:Dublin, Edinburgh, Lisbon, London.
  data.[N].startTime
    integer    Meeting start time (UTC time). The value is a Unix timestamp, in milliseconds.
  data.[N].endTime
    integer    Meeting end time (UTC time). The value is a Unix timestamp, in milliseconds.
    > * Online meeting: The meeting is ongoing. The value of endTime is the estimated meeting end time.
    > * Historical meeting: The meeting has ended. The value of endTime is the time when the meeting ends.
  data.[N].duration
    integer    Meeting duration, in minutes.
    > * Online meeting: The meeting is ongoing. The value of duration is 0.
    > * Historical meeting: The meeting has ended. The value of duration is the actual duration of the meeting.
  data.[N].participants
    integer    Participants.
    >s A user is counted as a participant each time the user joins the meeting.
  data.[N].webinar
    boolean    Whether the meeting is a webinar.
```

## Output Examples

### Successful response example (HTTP 200)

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
      "deptName": "R \u0026 D department",
      "duration": 32,
      "endTime": 1618222194202,
      "participants": 52,
      "scheduserName": "Shenzhen Branch Secretary",
      "screenAlarm": "NO",
      "startTime": 1618220740926,
      "subject": "R \u0026 D morning meeting",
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
      "deptName": "R \u0026 D department",
      "duration": 208,
      "endTime": 1618222294202,
      "participants": 108,
      "scheduserName": "Shenzhen Branch Secretary",
      "screenAlarm": "NO",
      "startTime": 1618218740926,
      "subject": "Technical seminar",
      "timeZoneID": "56",
      "videoAlarm": "NO",
      "webinar": true
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
