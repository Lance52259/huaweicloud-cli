# ListRtcAbnormalEvent

Querying call exception details of a specified app.Data within 5 days can be queried.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/client/abnormalevent`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    query    application id
  --end_time
    required    string    query    End Time. UTC Time, Formatting: yyyy-mm-ddThh:mm:ssZ, like 2020-04-23T06:00:00Z. The query start time and end time cannot exceed one hour, When a single subscriber is queried, the query can be performed across days. The maximum query duration is one day.
  --start_time
    required    string    query    Start time. UTC Time, Formatting: yyyy-mm-ddThh:mm:ssZ, like 2020-04-23T06:00:00Z. The query start time and end time cannot exceed one hour, When a single subscriber is queried, the query can be performed across days. The maximum query duration is one day.
  --room_id
    optional    string    query    room id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcAbnormalEvent/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcAbnormalEvent/v1 --skeleton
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
    "end_time": "value",
    "room_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcAbnormalEvent/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  room_id
    string    Room ID.
  uid
    string    User ID.
  exp_id
    string    Experience ID.
  abnormal_list.[N].ts
    string    Timestamp of an exception event.
  abnormal_list.[N].event_id
    string    Exception event ID.
  abnormal_list.[N].peer_id
    string    Peer user ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "abnormal_list": [
        {
          "event_id": "18",
          "peer_id": "w138",
          "ts": "2020-04-23T08:00:00Z"
        }
      ],
      "exp_id": "954350051",
      "room_id": "ddmax1000-2",
      "uid": "sfu-PLAYER-18708-2-1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "400",
  "error_msg": "Invalid request parameter: play_domains"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
