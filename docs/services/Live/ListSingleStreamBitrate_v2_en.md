# ListSingleStreamBitrate

Queries the stream bitrate.

The maximum query time span is one day. You can query data over the past month.

The granularity of the returned bitrate data is 1 second.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/stream/bitrate`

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
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app
    required    string    query    Application name.
  --domain
    required    string    query    Ingest domain name.
  --stream
    required    string    query    Stream name.
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
    
    If this parameter is left blank, the current time is used by default. The end time must be later than the start time.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data over the past month.
    
    If this parameter is left empty, data over the past hour is queried by default.
  --type
    optional    string    query    Data type, the default value VIDEO is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListSingleStreamBitrate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListSingleStreamBitrate/v2 --skeleton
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
    "domain": "value",
    "end_time": "value",
    "start_time": "value",
    "stream": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListSingleStreamBitrate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bitrate_info_list.[N].publish_domain
    string    Domain name.
  bitrate_info_list.[N].app
    string    Application name.
  bitrate_info_list.[N].stream
    string    Stream name.
  bitrate_info_list.[N].start_time
    string    Time when sampling starts. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  bitrate_info_list.[N].end_time
    string    Time when sampling ends. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  bitrate_info_list.[N].data_list.[N]
    array<integer>    List of bitrates, in kbit/s.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bitrate_info_list": [
    {
      "app": "app",
      "data_list": [
        100,
        200
      ],
      "end_time": "2020-06-05T07:00:00Z",
      "publish_domain": "example.huawei.com",
      "start_time": "2020-06-04T07:00:00Z",
      "stream": "stream"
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
