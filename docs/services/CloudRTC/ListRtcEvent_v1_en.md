# ListRtcEvent

Querying call exception details of a specified app.Data within 5 days can be queried.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/client/event`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    query    application id
  --end_time
    required    string    query    End Time. UTC Time, Formatting: yyyy-mm-ddThh:mm:ssZ, like 2020-04-23T06:00:00Z. The query start time and end time cannot exceed one hour, When a single subscriber is queried, the query can be performed across days. The maximum query duration is one day.
  --start_time
    required    string    query    Start time. UTC Time, Formatting: yyyy-mm-ddThh:mm:ssZ, like 2020-04-23T06:00:00Z. The query start time and end time cannot exceed one hour, When a single subscriber is queried, the query can be performed across days. The maximum query duration is one day.
  --room_id
    optional    string    query    room id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcEvent/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcEvent/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "end_time": "value",
    "room_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcEvent/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ctime
    string    Time
  event_id
    string    Abnormal event ID
  event_info
    string    Abnormal event information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "ctime": "2021-03-18T02:50:34Z",
      "event_info": "{\"deviceModel\": \"Huawei-HMA-AL00\", \"nickName\": \"nc\", \"failMessage\": \"error_code error_msg\", \"ACSAddr\": \"121.37.223.76\", \"SFUAddr\": \"121.37.201.84\", \"aPort\": 12082, \"accessNet\": \"4g\", \"app\": \"5f6330c14b0b0a3d81ef53e2\", \"carrier\": \"CMCC\", \"corp\": \"\", \"ctime\": \"2021-03-18T10:50:34.000+08:00\", \"dPort\": 0, \"domain\": \"5f6330c14b0b0a3d81ef53e2.cloudrtc.myhuaweicloud.com\", \"event\": 1, \"failReason\": 9, \"ipCity\": \"SZ\", \"ipIsp\": \"CMCC\", \"ipProvince\": \"GD\", \"isRejoin\": 1, \"localAddr\": \"\", \"nodeName\": \"other\", \"platform\": \"android 10\", \"role\": 1, \"roomid\": \"ops0318\", \"roomuuid\": \"b59fa488879411ebbfb4df848f3367c8\", \"session\": \"b5784609879411ebaabfa7962631395b\", \"start\": 1616035834, \"stime\": \"2021-03-18T10:51:05+08:00\", \"success\": 1, \"suuid\": \"5AB8EB77EF68456FA7192AE0E1ED9D0B\", \"uid\": \"yrp\", \"useragent\": \"Redmi Note 7\", \"v\": \"1.0.9.1\", \"vPort\": 12080}",
      "evnet_id": "18"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "400",
  "error_msg": "need app_id room_id args"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
