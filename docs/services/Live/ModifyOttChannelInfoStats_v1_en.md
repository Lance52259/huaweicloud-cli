# ModifyOttChannelInfoStats

Changes the channel status.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/ott/channels/state`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --app_name
    required    string    body    Group name or application name.
  --domain
    required    string    body    Ingest domain name of a channel.
  --id
    required    string    body    Unique ID of a channel. This parameter is mandatory. You are not advised to enter underscores (_) in a channel ID. Otherwise, transcoding and snapshot capturing will be affected.
  --state
    required    string    body    Channel status.
    - **ON**: After a channel is delivered, functions such as stream pull, transcoding, and recording are automatically enabled.
    - **OFF**: Only the channel information is saved but the channel is not started.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ModifyOttChannelInfoStats/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyOttChannelInfoStats/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "id": "channelId",
    "state": "ON"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ModifyOttChannelInfoStats/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result_code
    string    Error code.
  result_msg
    string    Error description.
  domain
    string    Ingest domain name.
  app_name
    string    Group name or application name. This parameter is mandatory.
  id
    string    Unique ID of a channel. This parameter is mandatory.
  sources.[N].url
    string    RTMP ingest URL.
  sources.[N].bitrate
    integer    Bitrate.
    
    Unit: bit/s. Value range: 0–104,857,600 (100 Mbit/s)
  sources.[N].width
    integer    Width corresponding to the resolution. Value range: 0–4096 (4K)
  sources.[N].height
    integer    Height corresponding to the resolution. Value range: 0–2160 (4K)
  sources.[N].enable_snapshot
    boolean    Whether to use the stream for snapshot capturing.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100000000",
  "result_msg": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100011001",
  "result_msg": "Request parameters is invalid, channel state has been turned OFF"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
