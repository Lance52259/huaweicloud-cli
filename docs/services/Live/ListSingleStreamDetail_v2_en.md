# ListSingleStreamDetail

Queries stream monitoring data, including the frame rate, bitrate, and stream interruption.

The maximum query time span is one day. You can query data over the past month.

The granularity of the returned bitrate data is 1 second.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/stream-detail`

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
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
    
    The maximum query time span is one day. You can query data over the past month.
    
    If this parameter is left blank, the current time is used by default. The end time must be later than the start time.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
    
    The maximum query time span is one day. You can query data over the past month.
    
    If this parameter is left empty, data over the past hour is queried by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListSingleStreamDetail/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListSingleStreamDetail/v2 --skeleton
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
hcloud Live ListSingleStreamDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  video_framerate.[N].start_time
    string    Sampling start time. The date format complies with the ISO 8601 standard and the UTC time is used. The format is YYYY-MM-DDThh:mm:ssZ.
  video_framerate.[N].end_time
    string    Sampling end time. The date format complies with the ISO 8601 standard and the UTC time is used. The format is YYYY-MM-DDThh:mm:ssZ.
  video_framerate.[N].data_list.[N]
    array<integer>    Stream monitoring data list
  video_bitrate.[N].start_time
    string    Sampling start time. The date format complies with the ISO 8601 standard and the UTC time is used. The format is YYYY-MM-DDThh:mm:ssZ.
  video_bitrate.[N].end_time
    string    Sampling end time. The date format complies with the ISO 8601 standard and the UTC time is used. The format is YYYY-MM-DDThh:mm:ssZ.
  video_bitrate.[N].data_list.[N]
    array<integer>    Stream monitoring data list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app": "app",
  "publish_domain": "example.huawei.com",
  "stream": "stream",
  "video_bitrate": [
    {
      "data_list": [
        1326,
        1268,
        775
      ],
      "end_time": "2022-02-04T07:00:02Z",
      "start_time": "2022-02-04T07:00:00Z"
    },
    {
      "data_list": [
        1021,
        2022
      ],
      "end_time": "2022-02-04T07:00:07Z",
      "start_time": "2022-02-04T07:00:05Z"
    }
  ],
  "video_framerate": [
    {
      "data_list": [
        21,
        22
      ],
      "end_time": "2022-02-04T07:00:02Z",
      "start_time": "2022-02-04T07:00:00Z"
    },
    {
      "data_list": [
        13,
        34,
        21
      ],
      "end_time": "2022-02-04T07:00:07Z",
      "start_time": "2022-02-04T07:00:05Z"
    }
  ]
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
