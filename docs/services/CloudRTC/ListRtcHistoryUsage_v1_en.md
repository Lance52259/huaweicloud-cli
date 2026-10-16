# ListRtcHistoryUsage

This API is used to query usage data of various services in a past period.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/history/usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CloudRTC ListRtcHistoryUsage/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcHistoryUsage/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CloudRTC ListRtcHistoryUsage/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
