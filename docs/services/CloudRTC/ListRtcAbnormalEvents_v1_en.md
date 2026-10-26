# ListRtcAbnormalEvents

Queries call exception details of a specified application.

The maximum query time span is one day.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/rtc/data/abnormal-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --app
    required    string    query    App ID
  --end_time
    optional    string    query    End time of the query (UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T07:00:00Z). If this parameter is not specified, the current time is used by default.
  --limit
    optional    integer    query    Number of results. The default value is 10.
  --offset
    optional    integer    query    Query offset. The default value is 0.
  --room_id
    optional    string    query    Room ID
  --start_time
    optional    string    query    Start time of the query (UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z). If this parameter is not specified, the data of the last hour is read by default.
  --uid
    optional    string    query    User ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcAbnormalEvents/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcAbnormalEvents/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "app": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "room_id": "value",
    "start_time": "value",
    "uid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcAbnormalEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of exceptions
  events.[N].time
    string    Sampling time. The date format complies with the ISO 8601 standard and the UTC time is used. The format is YYYY-MM-DDThh:mm:ssZ.
  events.[N].uid
    string    ID of the user with an exception
  events.[N].room_id
    string    ID of the room with an exception
  events.[N].stage
    string    Abnormal phase
    - join_room: joining a room
    - communication: The call is in progress.
  events.[N].location
    string    Event occurrence location
    - local: The event occurs on the local client.
    - remote: The event occurs at the remote end.
  events.[N].peer_uid
    string    If the exception occurs at the remote end, peerid is the remote user ID. If the exception occurs at the local end, peerid is an empty string.
  events.[N].abnormal_type
    integer    Exception type
    - 1: It takes a long time to enter a room (longer than 5s).
    - 2: video frame freezing
    - 3: audio intermittence
  events.[N].abnormal_type_desc
    string    The exception type description corresponds to the exception type and supports internationalization. The options are as follows:
    - It takes a long time to enter a room (longer than 5s).
    Video freezing
    Audio freezing
  events.[N].abnormal_factor
    integer    Abnormal factors
    
    When the exception type is 1, the value range of the exception factor is as follows:
    - 1: The link fails to be established.
    - 2: The room is not idle.
    - 3: The server is abnormal.
    - 4: The server returns 503.
    - 5: Authentication failed.
    - 6: Authentication reattempt
    - 7: Clock synchronization fails.
    - 8: The URL is incorrect.
    - 9: An internal exception occurs on the terminal.
    - 90000004: The response to the signaling sent by the SDK for joining a room times out.
    - 90100009: The web system does not receive the configuration information delivered by the MSP.
    - 90100008: The WebSocket link fails to be established.
    - 10000001: exception information returned by the server
    - 31000003: exception information returned by the server
    - 32000030: exception information returned by the server
    - 15: SDP setting exception in the browser.
    
    When the exception type is 2 or 3, the options are as follows:
    - 1: The system CPU usage is high.
    - 2: The CPU usage of the app is high.
    - 3: uplink audio network delay
    - 4: uplink audio network jitter
    - 5: uplink video network delay
    - 6: uplink video network jitter
    - 7: downlink audio network delay
    - 8: downlink audio network jitter
    - 9: downlink video network delay
    - 10: downlink video network jitter
    - 11: uplink audio packet loss
    - 12: uplink video packet loss
    - 13: downlink audio packet loss
    - 14: downlink video packet loss
    - 15: No sound is heard in the downlink audio.
    - 16: others
    - 17: The peer user is offline.
    - 18: The peer user has no code stream.
    - 19: no frame rate of the peer user
    - 20: There is no downlink code stream on the local server.
    - 21: no frame rate on the downlink of the local server
  events.[N].abnormal_factor_desc
    string    Exception factor description, which supports internationalization.
    
    When the exception type is 1, the exception factor description corresponds to the exception factor. The options are as follows:
    - Link setup failure
    - The room is not idle.
    - Server exception
    - The server returns 503.
    -Authentication failed
    - Authentication reattempt
    - Time synchronization failure.
    - Incorrect URL.
    - An internal error occurs on the terminal.
    - The response to the signaling sent by the SDK for joining a room times out.
    - The web system does not receive the configuration information delivered by the MSP.
    - The WebSocket link fails to be established.
    - Exception information returned by the server.
    - Exception information returned by the server.
    - Exception information returned by the server.
    - An exception occurred when setting the SDP in the browser.
    
    When the exception type is 2 or 3, the exception factor description corresponds to the exception factor. The options are as follows:
    - Heavy system CPU usage
    - Heavy app CPU usage
    - Uplink audio latency
    - Uplink audio jitter
    - Uplink video latency
    - Uplink video jitter
    - Downlink audio latency
    - Downlink audio jitter
    - Downlink video latency
    - Downlink video jitter
    - Uplink audio packet loss
    - Uplink video packet loss
    - Downlink audio packet loss
    - Downlink video packet loss
    - No sound is heard in the downlink audio.
    Others
    - The peer user is offline.
    - The peer user has no code stream.
    - No frame rate of the peer user
    - There is no downlink code stream on the local server.
    - Downlink No Frame Rate of Local Server
    
    In other cases, the exception factor is described as follows: Others
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "abnormal_factor": 13,
      "abnormal_factor_desc": "Downlink audio packet loss",
      "abnormal_type": 3,
      "abnormal_type_desc": "Audio freezing",
      "location": "remote",
      "peer_uid": "3cc0863505cc11eca3b9cb30b1856de8",
      "room_id": "3b48d9db05cc11ecb1e78fe304a40b8f",
      "stage": "communication",
      "time": "2021-08-25T17:45:00Z",
      "uid": "3d00ea7405cc11eca3b919d9aaa81457"
    },
    {
      "abnormal_factor": 14,
      "abnormal_factor_desc": "Downlink video packet loss",
      "abnormal_type": 2,
      "abnormal_type_desc": "Video freezing",
      "location": "remote",
      "peer_uid": "3cc0863505cc11eca3b9cb30b1856de8",
      "room_id": "3b48d9db05cc11ecb1e78fe304a40b8f",
      "stage": "communication",
      "time": "2021-08-25T17:45:00Z",
      "uid": "3d00ea7405cc11eca3b919d9aaa81457"
    }
  ],
  "total": 2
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
