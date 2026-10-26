# ListRtcHistoryUsage

This API is used to query usage data of various services in a past period.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/history/usage`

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
  --end_date
    required    string    query    Queries end time. UTC time in the format of YYYY-MM-DD, for example, 2020-04-23.
  --metric
    required    string    query    Data type.
    - CommunicationDuration: audio and video call duration
    - TranscodeDuration: transcoding duration
    - RecordDuration: recording duration
  --start_date
    required    string    query    Time when the query starts. UTC time in the format of YYYY-MM-DD, for example, 2020-04-23. If this parameter is not specified, data of the last day is read by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcHistoryUsage/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcHistoryUsage/v1 --skeleton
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
    "metric": "value",
    "start_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcHistoryUsage/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  usage.[N].date
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DD.
  usage.[N].video_sd
    integer    SD video duration, in seconds.
  usage.[N].video_hd
    integer    HD video duration, in seconds.
  usage.[N].video_hdp
    integer    UHD video duration, in seconds.
  usage.[N].audio
    integer    Audio duration, in seconds.
  usage.[N].total_duration
    integer    Total audio and video duration, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "usage": [
    {
      "audio": 1,
      "date": "2020-06-04",
      "total_duration": 4,
      "video_hd": 1,
      "video_hdp": 1,
      "video_sd": 1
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
