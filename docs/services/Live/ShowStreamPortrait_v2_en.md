# ShowStreamPortrait

Queries the playback profile of a stream.

The maximum query time span is one day. You can query data over the past 31 days.

Play duration information (**play_duration**) of streams using the HLS protocol is not collected.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/stream-portraits`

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
  --play_domain
    required    string    query    Streaming domain name.
  --time
    required    string    query    Date of which the data you want to query. The format must comply with the ISO 8601 standard and is YYYYMMDD, for example, 20200904. You can query data over the last 31 days (excluding the current day).
  --stream
    optional    string    query    Stream name.
```

## Examples

1. Run `hcloud Live ShowStreamPortrait/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowStreamPortrait/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domain": "value",
    "stream": "value",
    "time": "value"
  }
}
```

```bash
hcloud Live ShowStreamPortrait/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stream_portraits.[N].time
    string    Date of which the data you want to query. The format must comply with the ISO 8601 standard and is YYYYMMDD, for example, 20200904. Data of the playback profiles from 00:00 to 23:59 on this day will be collected.
  stream_portraits.[N].flow
    integer    Total traffic, in bytes.
  stream_portraits.[N].play_duration
    integer    Total playback duration, in seconds.
  stream_portraits.[N].request_count
    integer    Total number of requests.
  stream_portraits.[N].user_count
    integer    Total number of viewers calculated based on IP address.
  stream_portraits.[N].peak_user_count
    integer    Peak number of viewers, which is calculated based on session IDs for the FLV and RTMP protocols, or IP addresses for other protocols. The number of viewers is collected every minute, and the highest value in the statistical period is returned.
  stream_portraits.[N].peak_bandwidth
    integer    Peak bandwidth. The unit is bit/s. The bandwidth usage is collected every 5 minutes, and the highest value in the statistical period is returned.
  stream_portraits.[N].push_duration
    integer    Total live stream pushing duration, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "stream_portraits": [
    {
      "flow": 10,
      "peak_bandwidth": 10,
      "peak_user_count": 10,
      "play_duration": 10,
      "push_duration": 10,
      "request_count": 10,
      "time": 20200812,
      "user_count": 10
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: play_domain"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
