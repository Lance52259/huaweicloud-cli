# ListRtcRealtimeNetwork

Obtains the statistics on real-time network indicators of every minute in a specified period.

The maximum query time span is one day.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/realtime/network`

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
  --metric
    required    string    query    Data type.
    - VideoUpstreamExcellentTransRate: uplink high-quality transmission rate of videos on the client
    - AudioUpstreamExcellentTransRate: uplink high-quality transmission rate of audios on the client
    - VideoExcellentTransRate: end-to-end high-quality video transmission rate
    - AudioExcellentTransRate: end-to-end high-quality audio transmission rate
  --sdk_type
    required    string    query    SDK type.
    - native: non-web SDK
    - webrtc: web-based SDK
  --end_time
    optional    string    query    Time when the query ends. UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z. If this parameter is not specified, the current time is used by default.
  --room_id
    optional    string    query    Room ID.
  --start_time
    optional    string    query    Time when the query starts. UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z. If this parameter is not specified, data of the last hour is read by default.
```

## Examples

1. Run `hcloud CloudRTC ListRtcRealtimeNetwork/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcRealtimeNetwork/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_time": "value",
    "metric": "value",
    "room_id": "value",
    "sdk_type": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcRealtimeNetwork/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  network.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  network.[N].value
    number    Timestamp and indicator list at the corresponding time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network": [
    {
      "time": "2020-06-04T07:00:00Z",
      "value": 0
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
