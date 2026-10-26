# ListRtcAbnormalEventDimension

Queries the distribution of call exception details of a specified app in a specified period.

The maximum query time span is one day.

- Service: CloudRTC (CloudRTC)
- API Version: v1
- Request: `GET /v1/rtc/data/abnormal-event/dimension`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --app
    required    string    query    App ID
  --dimension
    optional    string    query    Group type. Two types can be specified at the same time.
    - abnormal_type: exception type
    - abnormal_factor: abnormal factor
  --end_time
    optional    string    query    End time of the query (UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T07:00:00Z). If this parameter is not specified, the current time is used by default.
  --room_id
    optional    string    query    Room ID
  --start_time
    optional    string    query    Start time of the query (UTC time in the format of YYYY-MM-DDThh:mm:ssZ, for example, 2020-04-23T06:00:00Z). If this parameter is not specified, the data of the last hour is read by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRtcAbnormalEventDimension/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRtcAbnormalEventDimension/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "app": "value",
    "dimension": "value",
    "end_time": "value",
    "room_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListRtcAbnormalEventDimension/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dimensions.[N].abnormal_type
    integer    Type of an exception:
    - 1: It takes a long time to enter a room (longer than 5s).
    - 2: video freezing
    - 3: audio freezing
  dimensions.[N].abnormal_type_desc
    string    The exception type description corresponds to the exception type and supports internationalization. The options are as follows:
    - It takes a long time to enter a room (longer than 5s).
    Video freezing
    Audio freezing
  dimensions.[N].abnormal_factor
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
    - 3: uplink audio delay
    - 4: uplink audio jitter
    - 5: uplink video delay
    - 6: uplink video jitter
    - 7: downlink audio delay
    - 8: downlink audio jitter
    - 9: downlink video delay
    - 10: downlink video jitter
    - 11: uplink audio packet loss
    - 12: Uplink video packet loss
    - 13: downlink audio packet loss
    - 14: downlink video packet loss
    - 15: No sound is heard in the downlink audio.
    - 16: others
    - 17: The peer user is offline.
    - 18: The peer user has no code stream.
    - 19: no frame rate of the peer user
    - 20: There is no downlink code stream on the local server.
    - 21: no frame rate on the downlink of the local server
  dimensions.[N].abnormal_factor_desc
    string    Exception factor description, which supports internationalization.
    
    When the exception type is 1, the exception factor description corresponds to the exception factor. The options are as follows:
    - Link setup failure
    - The room is not idle.
    - Server exception
    - The server returns 503.
    - Authentication failed
    - Authentication reattempt
    - Time synchronization failure.
    - Incorrect URL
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
    
    In other cases, the exception factor is described as **Others**.
  dimensions.[N].user_count
    integer    Number of users affected by an exception
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dimensions": [
    {
      "abnormal_factor": 14,
      "abnormal_factor_desc": "Downlink video packet loss",
      "abnormal_type": 2,
      "abnormal_type_desc": "Video freezing",
      "user_count": 1
    },
    {
      "abnormal_factor": 13,
      "abnormal_factor_desc": "Downlink audio packet loss",
      "abnormal_type": 3,
      "abnormal_type_desc": "Audio freezing",
      "user_count": 1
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
