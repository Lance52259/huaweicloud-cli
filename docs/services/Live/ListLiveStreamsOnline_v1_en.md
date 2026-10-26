# ListLiveStreamsOnline

This API is used to query an ongoing stream.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/realtime/streams`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publish_domain
    required    string    query    Ingest domain name.
  --app
    optional    string    query    Application name.
  --fuzzy_search_switch
    optional    boolean    query    Fuzzy query switch, which is used for stream fuzzy query
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --stream
    optional    string    query    Stream name. If the **stream** parameter is carried, the **app** parameter cannot be set to the default value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListLiveStreamsOnline/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListLiveStreamsOnline/v1 --skeleton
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
    "fuzzy_search_switch": true,
    "limit": 1,
    "offset": 1,
    "publish_domain": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListLiveStreamsOnline/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_page
    integer    Total number of pages.
  total_num
    integer    Total number of records.
  offset
    integer    Offset.
  limit
    integer    Number of records per page.
  request_id
    string    Unique ID of the request.
  streams.[N].publish_domain
    string    Domain name.
  streams.[N].app
    string    Application name.
  streams.[N].stream
    string    Stream name.
  streams.[N].video_codec
    string    Video encoding format
    - H264
    - H265
  streams.[N].audio_codec
    string    Audio coding format. Value: **AAC**.
  streams.[N].video_frame_rate
    integer    Video frame rate, in fps.
  streams.[N].audio_frame_rate
    integer    Audio frame rate, in fps.
  streams.[N].video_bitrate
    integer    Video bitrate, in kbit/s.
  streams.[N].audio_bitrate
    integer    Audio bitrate, in kbit/s.
  streams.[N].resolution
    string    Video resolution.
  streams.[N].client_ip
    string    IP address of the device that pushes streams.
  streams.[N].start_time
    string    Time when stream pushing starts. The value is in UTC format, for example, 2006-01-02T15:04:05Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "offset": 0,
  "request_id": "56b9f4dc-b282-48e0-a1a9-c50ffb06b687",
  "streams": [
    {
      "app": "live",
      "audio_bitrate": 68,
      "audio_codec": "AAC",
      "audio_frame_rate": 43,
      "client_ip": "192.168.0.100",
      "publish_domain": "push.example.huawei.com",
      "resolution": "640x360",
      "start_time": "2006-01-02T15:04:05Z",
      "stream": "test",
      "video_bitrate": 588,
      "video_codec": "H264",
      "video_frame_rate": 15
    }
  ],
  "total_num": 10,
  "total_page": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
