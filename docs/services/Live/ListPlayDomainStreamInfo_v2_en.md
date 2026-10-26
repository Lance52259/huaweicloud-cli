# ListPlayDomainStreamInfo

Queries the monitoring data of a streaming domain name. After a time point is entered, the bandwidth, number of online users, and protocol of all streams at the time point will be returned.

If no domain name is specified, the bandwidth, number of online users, and protocol of all streaming domain names of the tenant at the time point will be queried.

The granularity of the returned data is one minute.

You can query data over the past seven days, and the data delay is five minutes.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/stream/play-info`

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
    optional    string    header    Time when a request is sent. This parameter is mandatory for AK/SK authentication.
  --time
    required    string    query    Time when data is queried. The value is accurate to minute.
    
    The format must comply with the ISO 8601 standard (UTC time).
    
    Format: YYYY-MM-DDThh:mm:ssZ. The maximum query time span is seven days.
    
    The time must be an integral time point, for example, 2024-02-02T08:01:00Z.
  --play_domains
    optional    array<string>    query    Streaming domain name list. Up to 10 domain names can be queried. Separate domain names with commas (,).
    
    If no domain name is specified, the stream data of all streaming domain names of the tenant is queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListPlayDomainStreamInfo/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListPlayDomainStreamInfo/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domains": [
      "value1"
    ],
    "time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListPlayDomainStreamInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
  data_list.[N].play_domain
    string    Streaming domain name
  data_list.[N].stream
    string    Played stream name
  data_list.[N].protocol
    string    Streaming protocol, which can be FLV, HLS, or RTMP.
  data_list.[N].bandwidth
    integer    Specifies the bandwidth value when the granularity is one minute. The unit is bit/s.
  data_list.[N].online
    integer    Number of online users at the granularity of one minute.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "bandwidth": 1245,
      "online": 123,
      "play_domain": "play.example.com",
      "protocol": "hls",
      "stream": "test_stream_01"
    },
    {
      "bandwidth": 1025,
      "online": 60,
      "play_domain": "play.example.com",
      "protocol": "hls",
      "stream": "test_stream_02"
    },
    {
      "bandwidth": 3242,
      "online": 546,
      "play_domain": "play.example01.com",
      "protocol": "flv",
      "stream": "test_stream_03"
    }
  ],
  "time": "2024-06-06T08:00:00Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: domains"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
