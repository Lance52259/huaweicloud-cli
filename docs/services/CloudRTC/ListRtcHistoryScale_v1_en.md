# ListRtcHistoryScale

This API is used to query scale data of indicators of each day in the last 31 days. You cannot obtain the number of rooms and users of the current day.

The maximum query time span is 31 days.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/history/scale`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID, which is the same as that used in the URI. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app
    required    string    query    Application identifier.
  --metric
    required    array<string>    query    Data type.
    - UserCount: number of users in calls. The users with the same user ID in different channels are counted as different users.
    - SessionCount: number of calls. Each time a user joins a channel, a call is counted.
    - RoomCount: number of rooms. A call room is counted from the time when a user joins a room to the time when all users leave the room.
    - MaxOnlineUserCount: maximum number of concurrent online users
    - MaxOnlineRoomCount: maximum number of online rooms
    - CommunicationDuration: audio and video call duration
    - VideoCommunicationDuration: video call duration
    - AudioCommunicationDuration: audio call duration
  --end_date
    optional    string    query    Queries end time. UTC time in the format of YYYY-MM-DD, for example, 2020-04-23.
  --start_date
    optional    string    query    Start time of the query (UTC time in the format of YYYY-MM-DD, for example, 2020-04-23). If this parameter is not specified, the data of the last day is read by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcHistoryScale/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcHistoryScale/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_date": "value",
    "metric": [
      "value1"
    ],
    "start_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcHistoryScale/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  scale.[N].date
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DD.
  scale.[N].user_count
    integer    Number of users in a call, that is, the total number of UIDs.
  scale.[N].session_count
    integer    Total number of sessions.
  scale.[N].room_count
    integer    Number of rooms.
  scale.[N].max_online_user_count
    integer    Maximum number of concurrent online users.
  scale.[N].max_online_room_count
    integer    Maximum number of concurrent online rooms.
  scale.[N].communication_duration
    integer    Total audio and video duration, in seconds.
  scale.[N].video_communication_duration
    integer    Total video duration, in seconds.
  scale.[N].audio_communication_duration
    integer    Total audio duration, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scale": [
    {
      "audio_communication_duration": 132,
      "communication_duration": 123,
      "date": "2020-06-04",
      "max_online_room_count": 4,
      "max_online_user_count": 5,
      "room_count": 3,
      "session_count": 1,
      "user_count": 1,
      "video_communication_duration": 234
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app' is not present"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
