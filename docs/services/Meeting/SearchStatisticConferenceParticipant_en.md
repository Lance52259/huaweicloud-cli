# SearchStatisticConferenceParticipant

* This API is used to query statistics about meeting participants in an enterprise by day or month.
* This API is used to query attendance statistics about hard terminals in an enterprise by day or month.
* This API is used to query statistics about meeting devices in an enterprise by day or month.
* Permission role = Premium/Standard edition enterprise + Administrator

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/metrics/dashboard/statistic/conference/participant`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --category
    required    string    query    Query category. The options are as follows:
    * user_participate_info: user attendance statistics.
    * hard_terminal_participate_info: hard terminal attendance statistics.
    * participant_type_info: participant device statistics.
  --endTime
    required    string    query    End time of the query. The format depends on the value of timeUnit.
    * When timeUnit is set to D, the format is yyyy-MM-dd. In this case, the interval between startTime and endTime cannot exceed 31 days.
    * When timeUnit is set to M, the format is yyyy-MM. In this case, the interval between startTime and endTime cannot exceed 12 months.
  --startTime
    required    string    query    Start time of the query. The format depends on the value of timeUnit.
    * When timeUnit is set to D, the format is yyyy-MM-dd. In this case, the interval between startTime and endTime cannot exceed 31 days.
    * When timeUnit is set to M, the format is yyyy-MM. In this case, the interval between startTime and endTime cannot exceed 12 months.
  --timeUnit
    required    string    query    Query time dimension. The options are as follows:
    * D: by day.
    * M: by month.
  --limit
    optional    integer    query    Number of records to be queried.
    * Value range: 1 to 500. The default value is 20.
  --offset
    optional    integer    query    Query offset.
    * The value is greater than or equal to 0.
    If the value is * greater than or equal to the maximum number of records, the data on the last page is returned.
    The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchStatisticConferenceParticipant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchStatisticConferenceParticipant --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "endTime": "value",
    "limit": 1,
    "offset": 1,
    "startTime": "value",
    "timeUnit": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchStatisticConferenceParticipant --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].time
    string    Date/Month.
  data.[N].confUserName
    string    Participant name.
    This parameter is valid only when category is set to user_participate_info.
  data.[N].confUserAccount
    string    Participant account.
    This parameter is valid only when category is set to user_participate_info.
  data.[N].confUserDeptName
    string    Department to which the participant belongs.
    This parameter is valid only when category is set to user_participate_info.
  data.[N].confUserCount
    string    Number of times the user attends meetings.
    This parameter is valid only when category is set to user_participate_info.
  data.[N].confUserDuration
    string    Attendance duration of the participant, in seconds.
    This parameter is valid only when category is set to user_participate_info.
  data.[N].confHardTerminalName
    string    Name of a hard terminal.
    This parameter is valid only when category is set to hard_terminal_participate_info.
  data.[N].confHardTerminalModel
    string    Hard terminal model.
    This parameter is valid only when category is set to hard_terminal_participate_info.
  data.[N].confHardTerminalUserId
    string    User ID of the hard terminal.
    This parameter is valid only when category is set to hard_terminal_participate_info.
  data.[N].confHardTerminalCount
    string    Number of times the hard terminal attends meetings.
    This parameter is valid only when category is set to hard_terminal_participate_info.
  data.[N].confHardTerminalDuration
    string    Attendance duration of the hard terminal, in seconds.
    This parameter is valid only when category is set to hard_terminal_participate_info.
  data.[N].deviceType
    string    Attendance device type.
    This parameter is valid only when category is set to participant_type_info.
  data.[N].deviceVersion
    string    Device version.
    This parameter is valid only when category is set to participant_type_info.
  data.[N].deviceAttendanceCount
    string    Number of times the device attends meetings.
    This parameter is valid only when category is set to participant_type_info.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "data": [
    {
      "confUserAccount": "lingwenhai",
      "confUserCount": "1",
      "confUserDeptName": "1",
      "confUserDuration": "53",
      "confUserName": "linghaiwen",
      "time": "2021-04-18"
    },
    {
      "confUserAccount": "haiwenling",
      "confUserCount": "3",
      "confUserDeptName": "lingwenhai",
      "confUserDuration": "33",
      "confUserName": "zhaoyuwei",
      "time": "2021-04-19"
    },
    {
      "confUserAccount": "lingwenhai",
      "confUserCount": "2",
      "confUserDeptName": "lingwenhai",
      "confUserDuration": "22",
      "confUserName": "linghaiwen",
      "time": "2021-04-19"
    }
  ],
  "limit": 4,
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
