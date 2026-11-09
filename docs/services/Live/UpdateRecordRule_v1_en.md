# UpdateRecordRule

This API is used to modify a recording template. The modified recording template only takes effect for streams that are pushed after the template is modified.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/record/rules/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Template ID, which is returned after the template is created.
  --app
    required    string    body    Application name. To match any application, set this parameter to a wildcard character (*). Exact application matching is preferred. If no application is matched, all applications will be matched.
  --default_record_config.obs_addr.bucket
    required    string    body    OBS bucket name.
  --default_record_config.obs_addr.location
    required    string    body    ID of the region where the OBS bucket resides.
  --default_record_config.obs_addr.object
    required    string    body    OBS object path, which complies with the OBS object definition. If this parameter is left empty, recordings will be saved to the root directory.
  --default_record_config.record_format.[N]
    required    array<string>    body    Recording format. Supported values: **FLV**, **HLS**, and **MP4** (case-sensitive).
  --publish_domain
    required    string    body    Ingest domain name.
  --stream
    required    string    body    Stream name. To match any stream, set this parameter to a wildcard character (*). Exact stream matching is preferred. If no stream is matched, all streams will be matched.
  --default_record_config.flv_config.record_cycle
    optional    integer    body    Periodic recording duration, in seconds. The value ranges from 1 minute to 12 hours.
  --default_record_config.flv_config.record_max_duration_to_merge_file
    optional    integer    body    Interval threshold for combining FLV chunks. If the stream interruption duration exceeds this threshold, a new file will be generated. The unit is second. If the value is set to **0**, a new file will be generated once the stream is interrupted. The default value is **0**.
  --default_record_config.flv_config.record_prefix
    optional    string    body    Path and file name prefix of an FLV file. The default value is **Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}*.
  --default_record_config.hls_config.record_cycle
    optional    integer    body    Periodic recording duration, in seconds. The value ranges from 1 minute (60 seconds) to 12 hours. If the value is 0, the entire stream is recorded as a file. (If the recording file duration exceeds 10 days, a new file is forcibly created.)
  --default_record_config.hls_config.record_max_duration_to_merge_file
    optional    integer    body    Interval threshold for combining HLS chunks. If the stream interruption duration exceeds this threshold, a new file will be generated. The unit is second. If the value is set to **0**, a new file will be generated once the stream is interrupted. If the value is set to **-1**, the HLS chunks will be combined to the previous file generated within 30 days after the same stream is recovered. The default value is **0**.
  --default_record_config.hls_config.record_prefix
    optional    string    body    Path and file name prefix of an M3U8 file. The default value is **Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{stream}_{file_start_time}*.
  --default_record_config.hls_config.record_slice_duration
    optional    integer    body    Duration of a TS segment generated in HLS recording, in seconds. This parameter is optional. The default value is **10**. The value ranges from 2 to 60.
  --default_record_config.hls_config.record_ts_prefix
    optional    string    body    TS file name prefix. The default value is *{file_start_time_unix}_{file_end_time_unix}_{ts_sequence_number}*.
  --default_record_config.mp4_config.record_cycle
    optional    integer    body    Periodic recording duration, in seconds. The value ranges from 1 minute to 12 hours.
  --default_record_config.mp4_config.record_max_duration_to_merge_file
    optional    integer    body    Interval threshold for combining MP4 chunks. If the stream interruption duration exceeds this threshold, a new file will be generated. The unit is second. If the value is set to **0**, a new file will be generated once the stream is interrupted. The default value is **0**.
  --default_record_config.mp4_config.record_prefix
    optional    string    body    Path and file name prefix of the file. The default value is **Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}*.
  --record_type
    optional    string    body    Recording type. The options are **CONTINUOUS_RECORD** and **COMMAND_RECORD**. The default value is **CONTINUOUS_RECORD**.
    - CONTINUOUS_RECORD: continuous recording. Recording is triggered when streams are pushed to the recording system.
    - COMMAND_RECORD: command-based recording. After streams are pushed to the recording system, you must run commands to start and stop stream recording.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live UpdateRecordRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateRecordRule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app": "string",
    "default_record_config": {
      "flv_config": {
        "record_cycle": 0,
        "record_max_duration_to_merge_file": 0,
        "record_prefix": "string"
      },
      "hls_config": {
        "record_cycle": 0,
        "record_max_duration_to_merge_file": 0,
        "record_prefix": "string",
        "record_slice_duration": 0,
        "record_ts_prefix": "string"
      },
      "mp4_config": {
        "record_cycle": 0,
        "record_max_duration_to_merge_file": 0,
        "record_prefix": "string"
      },
      "obs_addr": {
        "bucket": "mybucket",
        "location": "cn-north-4",
        "object": "Record/"
      },
      "record_format": [
        {}
      ]
    },
    "publish_domain": "string",
    "record_type": "CONTINUOUS_RECORD",
    "stream": "string"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live UpdateRecordRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Template ID, which is returned by the server. This parameter does not need to be carried during creation or modification.
  publish_domain
    string    Ingest domain name.
  app
    string    Application name. To match any application, set this parameter to a wildcard character (*). Exact application matching is preferred. If no application is matched, all applications will be matched.
  stream
    string    Stream name. To match any stream, set this parameter to a wildcard character (*). Exact stream matching is preferred. If no stream is matched, all streams will be matched.
  record_type
    string    Recording type. The options are **CONTINUOUS_RECORD** and **COMMAND_RECORD**. The default value is **CONTINUOUS_RECORD**.
    - CONTINUOUS_RECORD: continuous recording. Recording is triggered when streams are pushed to the recording system.
    - COMMAND_RECORD: command-based recording. After streams are pushed to the recording system, you must run commands to start and stop stream recording.
  default_record_config.record_format.[N]
    array<string>    Recording format. Supported values: **FLV**, **HLS**, and **MP4** (case-sensitive).
  default_record_config.obs_addr.bucket
    string    OBS bucket name.
  default_record_config.obs_addr.location
    string    ID of the region where the OBS bucket resides.
  default_record_config.obs_addr.object
    string    OBS object path, which complies with the OBS object definition. If this parameter is left empty, recordings will be saved to the root directory.
  default_record_config.hls_config.record_cycle
    integer    Periodic recording duration, in seconds. The value ranges from 1 minute (60 seconds) to 12 hours. If the value is 0, the entire stream is recorded as a file. (If the recording file duration exceeds 10 days, a new file is forcibly created.)
  default_record_config.hls_config.record_prefix
    string    Path and file name prefix of an M3U8 file. The default value is **Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{stream}_{file_start_time}*.
  default_record_config.hls_config.record_ts_prefix
    string    TS file name prefix. The default value is *{file_start_time_unix}_{file_end_time_unix}_{ts_sequence_number}*.
  default_record_config.hls_config.record_slice_duration
    integer    Duration of a TS segment generated in HLS recording, in seconds. This parameter is optional. The default value is **10**. The value ranges from 2 to 60.
  default_record_config.hls_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining HLS chunks. If the stream interruption duration exceeds this threshold, a new file will be generated. The unit is second. If the value is set to **0**, a new file will be generated once the stream is interrupted. If the value is set to **-1**, the HLS chunks will be combined to the previous file generated within 30 days after the same stream is recovered. The default value is **0**.
  default_record_config.flv_config.record_cycle
    integer    Periodic recording duration, in seconds. The value ranges from 1 minute to 12 hours.
  default_record_config.flv_config.record_prefix
    string    Path and file name prefix of an FLV file. The default value is **Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}*.
  default_record_config.flv_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining FLV chunks. If the stream interruption duration exceeds this threshold, a new file will be generated. The unit is second. If the value is set to **0**, a new file will be generated once the stream is interrupted. The default value is **0**.
  default_record_config.mp4_config.record_cycle
    integer    Periodic recording duration, in seconds. The value ranges from 1 minute to 12 hours.
  default_record_config.mp4_config.record_prefix
    string    Path and file name prefix of the file. The default value is **Record/{publish_domain}/{app}/{record_type}/{record_format}/{stream}_{file_start_time}/{file_start_time}*.
  default_record_config.mp4_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining MP4 chunks. If the stream interruption duration exceeds this threshold, a new file will be generated. The unit is second. If the value is set to **0**, a new file will be generated once the stream is interrupted. The default value is **0**.
  create_time
    string    Creation time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  update_time
    string    Modification time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
