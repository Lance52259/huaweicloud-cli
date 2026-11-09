# ShowChannelStatistic

Querying channel statistics (input stream SCTE35 signals).

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ott/channels/statistic`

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
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --app_name
    required    string    body    Group name or application name. This parameter is mandatory.
  --domain
    required    string    body    Ingest domain name.
  --id
    required    string    body    Unique ID of a channel. This parameter is mandatory.
  --type
    required    string    body    Type of the statistics. The value is scte35.
  --region_type
    optional    string    body    Region type corresponding to the channel.
  --scte35.end_time
    optional    integer    body    Indicates the end time of the query signal (unix time), in seconds. The actual value is greater than that of start_time.
  --scte35.start_time
    optional    integer    body    Indicates the start time of querying signals, in seconds.
  --scte35.type
    optional    string    body    Signal type: all, splice_insert, or time_signal.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowChannelStatistic/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowChannelStatistic/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "id": "channelId",
    "region_type": "master",
    "scte35": {
      "end_time": 1741658609,
      "start_time": 1741650609,
      "type": "all"
    },
    "type": "scte35"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ShowChannelStatistic/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Ingest domain name.
  app_name
    string    Group name or application name. This parameter is mandatory.
  id
    string    Unique ID of a channel. This parameter is mandatory.
  type
    string    Type of the statistics. The value is scte35.
  scte35.total
    integer    Indicates the total number of scet35 records.
  scte35.scte35_info.[N].type
    string    Signal type. The value can be splice_insert or time_signal.
  scte35.scte35_info.[N].event_id
    integer    Event ID of the advertisement signal. The first value of Time Signal is displayed in the array.
  scte35.scte35_info.[N].start_date
    integer    Execution time of the advertisement signal, in seconds.
  scte35.scte35_info.[N].duration
    integer    Duration of the advertisement signal. The value -1 indicates that the advertisement signal is not carried. The unit is second.
  scte35.scte35_info.[N].segmentation_type
    string    Advertisement segmentation type.
  scte35.scte35_info.[N].base64_data
    string    Base64 value of the original advertisement signal data.
  scte35.scte35_info.[N].raw_splice
    string    Full information about ad signals.
  scte35.scte35_info.[N].region_type
    string    Region type corresponding to the ad signal.
  scte35.scte35_info.[N].region
    string    The region area corresponding to the advertisement signal.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_name": "live",
  "domain": "www.huaweiott.pushdomain.com",
  "id": "channelId",
  "scte35": {
    "scte35_info": [
      {
        "base64_data": "/DAlAAAAAAAAAP/wFAUAAAABf+/+AGAhYP4AKTLgAAEAAAAAjhdvmA==",
        "duration": 120,
        "event_id": 100,
        "raw_splice": "{\"table_id\":252,\"section_syntax_indicator\":false,\"private_indicator\":false,\"section_length\":32,\"protocol_version\":0,\"encrypted_packet\":false,\"encryption_algorithm\":0,\"pts_adjustment\":0,\"cw_index\":0,\"tier\":0,\"splice_command_length\":15,\"splice_command_type\":\"Splice Insert\",\"splice_command\":{\"splice_event_id\":9,\"splice_event_cancel_indicator\":false,\"out_of_network_indicator\":false,\"program_splice_flag\":true,\"duration_flag\":false,\"splice_immediate_flag\":false,\"splice_time\":{\"time_specified_flag\":true,\"pts_time\":429850800},\"unique_program_id\":0,\"avail_num\":0,\"avails_expected\":0},\"descriptor_loop_length\":0,\"descriptors\":[],\"crc32\":2510451559}",
        "segmentation_type": "Provider advertisement Start",
        "start_date": 1741594376,
        "type": "Splice Insert"
      },
      {
        "base64_data": "/DAlAAAAAAAAAP/wFAUAAAABf+/+AGAhYP4AKTLgAAEAAAAAjhdvmA==",
        "duration": 120,
        "event_id": 101,
        "raw_splice": "{\"table_id\":252,\"section_syntax_indicator\":false,\"private_indicator\":false,\"section_length\":32,\"protocol_version\":0,\"encrypted_packet\":false,\"encryption_algorithm\":0,\"pts_adjustment\":0,\"cw_index\":0,\"tier\":0,\"splice_command_length\":15,\"splice_command_type\":\"Splice Insert\",\"splice_command\":{\"splice_event_id\":9,\"splice_event_cancel_indicator\":false,\"out_of_network_indicator\":false,\"program_splice_flag\":true,\"duration_flag\":false,\"splice_immediate_flag\":false,\"splice_time\":{\"time_specified_flag\":true,\"pts_time\":429850800},\"unique_program_id\":0,\"avail_num\":0,\"avails_expected\":0},\"descriptor_loop_length\":0,\"descriptors\":[],\"crc32\":2510451559}",
        "segmentation_type": "Provider advertisement Start",
        "start_date": 1741594378,
        "type": "Splice Insert"
      }
    ],
    "total": 50
  },
  "type": "scte35"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.103011099",
  "error_msg": "query channel statistic failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
