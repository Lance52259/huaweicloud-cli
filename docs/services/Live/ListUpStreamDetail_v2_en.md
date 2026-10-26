# ListUpStreamDetail

Queries CDN upstream streaming quality data

The maximum query time span is one day. You can query data over the past seven days.

The returned CDN upstream streaming quality data is accurate to one minute.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/up-stream/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID, which is the same as that used in the URI. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --app
    required    string    query    App name
  --publish_domain
    required    string    query    Ingest domain name
  --stream
    required    string    query    Stream name
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data over the past one month.
    
    If this parameter is not specified, the current time is used by default. The end time must be later than the start time.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data over the past one month.
    
    If this parameter is not specified, data over the past one hour is queried by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListUpStreamDetail/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListUpStreamDetail/v2 --skeleton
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
    "end_time": "value",
    "publish_domain": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListUpStreamDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publish_domain
    string    Ingest domain name
  app
    string    App name
  stream
    string    Stream name
  data.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
  data.[N].fps
    integer    Frame rate, in FPS
  data.[N].rate
    integer    Bitrate, in kbit/s
  data.[N].delay
    integer    Latency, in milliseconds
  data.[N].gop_duration
    integer    Duration of the last GOP, in milliseconds
  data.[N].last_video_pts
    integer    Video DTS, in milliseconds
  data.[N].last_audio_pts
    integer    Audio DTS, in milliseconds
  data.[N].last_video_audio_pts_diff
    integer    Audio and video DTS difference, in milliseconds
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app": "stage",
  "data": [
    {
      "delay": 225,
      "fps": 29,
      "gop_duration": 1999,
      "last_audio_pts": 1224054,
      "last_video_audio_pts_diff": 0,
      "last_video_pts": 1224054,
      "rate": 8191,
      "time": "2020-04-23T07:00:00Z"
    },
    {
      "delay": 0,
      "fps": 28,
      "gop_duration": 0,
      "last_audio_pts": 10135125,
      "last_video_audio_pts_diff": 8,
      "last_video_pts": 10135133,
      "rate": 184,
      "time": "2020-04-23T07:00:00Z"
    }
  ],
  "publish_domain": "push-rtmp-l10-sg01.tiktokcdn.com",
  "stream": "stream-7159441965564594945"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: publish_domain"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
