# ListRtcClientQosDetails

This API is used to query the call quality indicators of a user.

Data of the last five days can be queried. The value of mid cannot be null. When real-time data is queried, the interval between the start time and end time cannot exceed 24 hours. Cross-day query is supported for query data of a single user.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/client/qos/details`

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
  --app_id
    required    string    query    Application ID.
  --end_time
    required    string    query    Time when the query ends. UTC time in the format of yyyy-mm-ddThh:mm:ssZ, for example, 2020-04-23T07:00:00Z.
  --mid
    required    string    query    Indicators to be queried. If this parameter is set to all, all indicators are returned. Use commas (,) to separate multiple indicators.
    - appcpu: CPU usage of a device app
    - syscpu: CPU usage of the device system
    - abit: audio bit rate on the device, in kbit/s
    - vbit: video bit rate on the device, in kbit/s
    - dbit: presentation bit rate on the device, in kbit/s
    - vfps: video frame rate on the device, in FPS
    - dfps: presentation frame rate on the device, in FPS
    - vblock: video freeze rate on the device (Video freeze is counted when the freeze duration reaches 600 ms.)
    - dblock: presentation freeze rate on the device (Presentation freeze is counted when the freeze duration reaches 600 ms.)
    - aloss: audio packet loss rate on the device
    - vloss: video packet loss rate on the device
    - dloss: presentation packet loss rate on the device
    - vwidth: video resolution width on the device
    - vheight: video resolution height on the device
    - dwidth: presentation resolution width on the device
    - dheight: presentation resolution height on the device
    - ajitter: audio jitter rate on the device
    - artt: audio latency on the device
    - vjitter: video jitter rate on the device
    - vrtt: video latency on the device
    - djitter: presentation jitter rate on the device
    - drtt: presentation latency on the device
  --room_id
    required    string    query    Room ID.
  --start_time
    required    string    query    Time when the query starts. UTC time in the format of yyyy-mm-ddThh:mm:ssZ, for example, 2020-04-23T06:00:00Z.
  --direction
    optional    string    query    Data direction, which can be uplink or downlink.
  --domain
    optional    string    query    Domain name.
  --limit
    optional    integer    query    Query result limits.
  --offset
    optional    integer    query    Query offset.
  --peer_id
    optional    string    query    Queries the ID of the user who receives streams.
  --stream_id
    optional    string    query    Stream ID
  --time_type
    optional    string    query    Query time type. stime indicates the database dotting time. If this parameter is not specified, the default value ctime is used.
  --user_id
    optional    string    query    Queries the user who sends streams.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcClientQosDetails/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcClientQosDetails/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "direction": "value",
    "domain": "value",
    "end_time": "value",
    "limit": 1,
    "mid": "value",
    "offset": 1,
    "peer_id": "value",
    "room_id": "value",
    "start_time": "value",
    "stream_id": "value",
    "time_type": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcClientQosDetails/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  room_id
    string    Room ID.
  data.[N].uid
    string    User ID.
  data.[N].peerid
    string    Peer user ID. The value 0 indicates local uplink data.
  data.[N].mid
    string    Indicator ID.
  data.[N].data.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  data.[N].data.[N].value
    number    Timestamp and indicator list at the corresponding time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "data": [
        {
          "time": "2022-06-04T06:06:00Z",
          "value": 433422
        },
        {
          "time": "2022-06-04T06:00:05Z",
          "value": 433422
        }
      ],
      "mid": "ajitter",
      "peerid": "30617",
      "uid": "30617"
    }
  ],
  "room_id": "73594089618272256"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app_id' is not present"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
