# ListTranscodeTaskDetail

Queries stream transcoding information, including the stream name, template, format, and duration.
The maximum query time span is one day. You can query data from the past 14 days.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/transcode/detail`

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
    optional    string    header    Time when a request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    query    Ingest domain name.
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data from the past 14 days.
    
    If this parameter is not specified, the current time will be used by default. The end time must be later than the start time.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data from the past 14 days.
    
    If this parameter is left empty, data from the past one day is queried by default.
  --stream_name_list
    optional    array<string>    query    List of stream names, which are separated by commas (,). A maximum of 100 stream names can be queried.
    If no stream name is specified, the data of all transcoded streams under the domain name is queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListTranscodeTaskDetail/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListTranscodeTaskDetail/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "start_time": "value",
    "stream_name_list": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListTranscodeTaskDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Ingest domain name.
  start_time
    string    Time when sampling starts. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  end_time
    string    Time when sampling ends. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  transcode_detail_list.[N].stream_name
    string    Stream name.
  transcode_detail_list.[N].template
    string    Transcoding template.
  transcode_detail_list.[N].code_rate_format
    string    Transcoding format (H.264/H.265).
  transcode_detail_list.[N].duration
    integer    Transcoding file duration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": "publish.example.com",
  "end_time": "2024-10-25T10:00:00Z",
  "start_time": "2024-10-24T10:00:00Z",
  "transcode_detail_list": [
    {
      "code_rate_format": "H264",
      "duration": 1000,
      "stream_name": "stream-xxxxxx_ld",
      "template": "ld"
    },
    {
      "code_rate_format": "H265",
      "duration": 1300,
      "stream_name": "stream-xxxxxx_hd5",
      "template": "hd5"
    }
  ]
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
