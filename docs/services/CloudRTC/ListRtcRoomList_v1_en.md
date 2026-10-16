# ListRtcRoomList

Lists rooms created in a specified period.

The maximum query time span is 90 days.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/rtc/rooms`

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
  --end_time
    optional    string    query    Time when the query ends. UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T07:00:00Z. If this parameter is not specified, the current time is used by default.
  --limit
    optional    integer    query    Total number of records in the query result.
  --offset
    optional    integer    query    Query offset.
  --room_id
    optional    string    query    Room ID.
  --start_time
    optional    string    query    Time when the query starts. UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z. If this parameter is not specified, data of the last hour is read by default.
  --state
    optional    string    query    Room status. The options are as follows:
    - RUNNING: The room is in use.
    - CLOSED: The room is closed.
```

## Examples

1. Run `hcloud CloudRTC ListRtcRoomList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcRoomList/v1 --skeleton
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
    "limit": 1,
    "offset": 1,
    "room_id": "value",
    "start_time": "value",
    "state": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcRoomList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  limit
    integer    Number of records in the query result.
  offset
    integer    Query offset.
  room_info_list.[N].domain
    string    Domain name.
  room_info_list.[N].app
    string    Application identifier.
  room_info_list.[N].room_id
    string    Room ID.
  room_info_list.[N].state
    string    Room status. The options are as follows:
     - RUNNING: The room is in use.
     - CLOSED: The room is closed.
  room_info_list.[N].duration
    integer    Room duration.
  room_info_list.[N].start_time
    string    Start time of the room, that is, the time when the first user joins the room. The value is UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T07:00:00Z.
  room_info_list.[N].end_time
    string    End time of the room, that is, the time when the last user leaves the room. The value is UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T07:00:00Z. If the room is not closed, a hyphen (-) is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 2,
  "offset": 0,
  "room_info_list": [
    {
      "app": "603f71bdfa163e500aff1106c8xxxxxx",
      "domain": "603f71bdfa163e500aff1106c8xxxxxx.sparkrtc.myhuaweicloud.com",
      "end_time": "-",
      "room_id": "ac146d0f2779916191716070xxxxxx",
      "start_time": "2021-04-23T09:55:30Z",
      "state": "RUNNING"
    }
  ],
  "total": 1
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
