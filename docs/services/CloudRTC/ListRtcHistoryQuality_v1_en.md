# ListRtcHistoryQuality

This API is used to query experience data of quality indicators in the last 31 days. You cannot obtain the experience data of the current day.

The maximum query time span is 31 days.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/history/quality`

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
    - JoinSuccessRate: success rate of joining a room
    - JoinSuccess5SecsRate: success rate of joining a room in 5 seconds
    - VideoFreezeRate: video freeze rate
    - AudioFreezeRate: audio freeze rate
    - FirstVideoRecvTime: time required for receiving the first video frame
    - FirstAudioRecvTime: time required for receiving the first audio frame
    - PullStreamSuccessRate: stream pulling success rate
    - PushStreamSuccessRate: stream pushing success rate
    - VideoUpstreamExcellentTransRate: uplink high-quality transmission rate of videos on the client
    - AudioUpstreamExcellentTransRate: uplink high-quality transmission rate of audios on the client
    - VideoExcellentTransRate: end-to-end high-quality video transmission rate
    - AudioExcellentTransRate: end-to-end high-quality audio transmission rate
    - VideoTransDelay: end-to-end video latency, in milliseconds. The average latency of all users on a day is used.
    - AudioTransDelay: end-to-end audio latency, in milliseconds. The average latency of all users on a day is used.
  --end_date
    optional    string    query    Time when the query ends. UTC time in the format of YYYY-MM-DD, for example, 2020-04-23.
  --start_date
    optional    string    query    Time when the query starts. UTC time in the format of YYYY-MM-DD, for example, 2020-04-23. If this parameter is not specified, data of the last day is read by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcHistoryQuality/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcHistoryQuality/v1 --skeleton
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
hcloud CloudRTC ListRtcHistoryQuality/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quality.[N].date
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DD.
  quality.[N].join_success_rate
    number    Success rate of joining a room. The value 1 indicates that the success rate is 100%.
  quality.[N].join_success_in5secs_rate
    number    Success rate of joining a room within 5 seconds. The value 1 indicates that the success rate is 100%.
  quality.[N].video_freeze_rate
    number    Video freeze rate. The value 1 indicates that the freeze rate is 100%.
  quality.[N].audio_freeze_rate
    number    Audio freeze rate. The value 1 indicates that the freeze rate is 100%.
  quality.[N].first_video_recv_time
    integer    Time required for receiving the first video frame, in milliseconds.
  quality.[N].first_audio_recv_time
    integer    Time required for receiving the first audio frame, in milliseconds.
  quality.[N].pull_stream_success_rate
    number    Success rate of stream pulling. The value 1 indicates that the success rate is 100%.
  quality.[N].push_stream_success_rate
    number    Success rate of stream pushing. The value 1 indicates that the success rate is 100%.
  quality.[N].video_upstream_excellent_trans_rate
    number    Uplink high-quality transmission rate of videos on the client. The value 1 indicates that the transmission rate is 100%.
  quality.[N].audio_upstream_excellent_trans_rate
    number    Uplink high-quality transmission rate of audios on the client. The value 1 indicates that the transmission rate is 100%.
  quality.[N].video_excellent_trans_rate
    number    E2E high-quality video transmission rate. The value 1 indicates that the transmission rate is 100%.
  quality.[N].audio_excellent_trans_rate
    number    E2E high-quality audio transmission rate. The value 1 indicates that the transmission rate is 100%.
  quality.[N].video_trans_delay
    number    E2E video network latency, in milliseconds. The value is the median of the network latency of all users of the current day.
  quality.[N].audio_trans_delay
    number    E2E audio network latency, in milliseconds. The value is the median of the network latency of all users of the current day.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quality": [
    {
      "date": "2020-06-04",
      "join_success_rate": 0.99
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
