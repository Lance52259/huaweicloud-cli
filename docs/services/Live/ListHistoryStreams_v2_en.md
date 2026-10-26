# ListHistoryStreams

Queries the historical stream list.

Ongoing streams cannot be queried.

The maximum query time span is one day.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/history/streams`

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
  --domain
    required    array<string>    query    Ingest domain name list. Up to 100 domain names can be queried. Separate domain names with commas (,). If multiple domain names are queried, the combined data of multiple domain names will be returned.
  --app
    optional    string    query    Application name.
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
    
    If this parameter is left empty, the current time is used by default. The maximum query time span is one day. The end time must be later than the start time.
  --limit
    optional    integer    query    Number of records on each page.
    
    Value range: 1 to 100.
    
    Default value: **10**
  --offset
    optional    integer    query    Page number. The default value is 0.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day.
    
    If this parameter is left empty, data over the past one day is queried by default.
  --stream
    optional    string    query    Stream name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListHistoryStreams/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListHistoryStreams/v2 --skeleton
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
    "domain": [
      "value1"
    ],
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListHistoryStreams/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  history_stream_list.[N].domain
    string    Ingest domain name
    
    - If the value of **type** is **0**, the value of this parameter is the streamer's ingest domain name.
    
    - If the value of **type** is **1**, the value of this parameter is a third-party ingest domain name.
  history_stream_list.[N].app
    string    Application name.
  history_stream_list.[N].stream
    string    Stream name.
  history_stream_list.[N].type
    integer    Stream push type. Possible values:
    
    - 0: stream push by the streamer
    
    - 1: stream push by a third party
  history_stream_list.[N].video_codec
    string    Video codec
  history_stream_list.[N].audio_codec
    string    Audio codec
  history_stream_list.[N].client_ip
    string    IP address of the streamer
  history_stream_list.[N].start_time
    string    Time when sampling starts. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  history_stream_list.[N].end_time
    string    Time when sampling ends. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  total
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history_stream_list": [
    {
      "app": "live",
      "audio_codec": "AAC",
      "client_ip": "127.0.0.1",
      "domain": "example.huawei.com",
      "end_time": "2020-06-05T07:00:00Z",
      "start_time": "2020-06-04T07:00:00Z",
      "stream": "stream",
      "type": 0,
      "video_codec": "H264"
    }
  ],
  "total": 100
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: domain"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
