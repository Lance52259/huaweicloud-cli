# CreateRecordRule

Creates or updates a recording rule.

- If the current application does not have a recording rule in the requested location, a new recording rule will be created.
- If the current application has a recording rule in the requested location, the recording rule will be replaced with the new one.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `POST /v2/apps/{{app_id}}/record-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app_id
    required    string    path    Application ID.
  --obs_addr.bucket
    required    string    body    OBS bucket name.
  --obs_addr.location
    required    string    body    ID of the region where the OBS bucket resides.
  --obs_addr.project_id
    required    string    body    Project ID of the region where the OBS bucket resides.
  --record_formats.[N]
    required    array<string>    body    Recording format: The HLS and MP4 formats are supported.
    
    - If HLS is configured, the HLSRecordConfig parameter must be carried.
    - If MP4 is configured, the MP4RecordConfig parameter must be carried.
  --hls_config.record_cycle
    optional    integer    body    Duration of periodic recording.
    
    Value range: [60,43200] or 0. If the value is 0, the entire stream is recorded as a file.
    
    Unit: second
  --hls_config.record_max_duration_to_merge_file
    optional    integer    body    Interval threshold for combining HLS chunks. If the stream interruption duration exceeds this threshold, a new file will be generated.
    
    The value ranges from -1 to 300. The default value is 0.
    
    Unit: second
    
    If the value is set to **0**, a new file will be generated once the stream is interrupted.
    - If the value is set to **-1**, the stream is appended to the original file after the stream is resumed (the interval does not exceed 30 days).
  --hls_config.record_prefix
    optional    string    body    Prefix of the M3U8 recording file containing the path and file name.
    
    Default value: {app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    The following special variables can be customized:
    - *app_id*: application ID
    - *record_format*: recording format
    - *stream*: stream name
    - *file_start_time*: file generation time
  --hls_config.record_slice_duration
    optional    integer    body    TS slice duration for HLS recording, which is optional.
    
    The value ranges from 2 to 60. The default value is 10.
    
    Unit: second
  --mp4_config.record_cycle
    optional    integer    body    Duration of periodic recording.
    
    Value range: [60, 10800].
    
    Unit: second
  --mp4_config.record_max_duration_to_merge_file
    optional    integer    body    Interval threshold for combining MP4 chunks. If the stream interruption duration exceeds this threshold, a new file will be generated.
    
    The value ranges from 0 to 300. The default value is 0.
    
    Unit: second
    
    If the value is set to **0**, a new file will be generated once the stream is interrupted.
  --mp4_config.record_prefix
    optional    string    body    Prefix of the recording file containing the path and file name.
    
    Default value: {app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    The following special variables can be customized:
    - *app_id*: application ID
    - *record_format*: recording format
    - *stream*: stream name
    - *file_start_time*: file generation time
  --obs_addr.object
    optional    string    body    OBS object path, which complies with the OBS Object definition. If this parameter is left empty, recordings will be saved to the root directory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC CreateRecordRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC CreateRecordRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hls_config": {
      "record_cycle": 0,
      "record_max_duration_to_merge_file": 0,
      "record_prefix": "string",
      "record_slice_duration": 0
    },
    "mp4_config": {
      "record_cycle": 0,
      "record_max_duration_to_merge_file": 0,
      "record_prefix": "string"
    },
    "obs_addr": {
      "bucket": "mybucket",
      "location": "cn-north-4",
      "object": "Record",
      "project_id": "string"
    },
    "record_formats": [
      {}
    ]
  },
  "path": {
    "app_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC CreateRecordRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  rule_id
    string    Rule ID, which is returned by the server. This parameter does not need to be carried during rule creation or modification.
  app_id
    string    Application ID.
  obs_addr.location
    string    ID of the region where the OBS bucket resides.
  obs_addr.project_id
    string    Project ID of the region where the OBS bucket resides.
  obs_addr.bucket
    string    OBS bucket name.
  obs_addr.object
    string    OBS object path, which complies with the OBS Object definition. If this parameter is left empty, recordings will be saved to the root directory.
  record_formats.[N]
    array<string>    Recording format: HLS or MP4.
  hls_config.record_cycle
    integer    Duration of periodic recording.
    
    Value range: [60,43200] or 0. If the value is 0, the entire stream is recorded as a file.
    
    Unit: second
  hls_config.record_prefix
    string    Prefix of the M3U8 recording file containing the path and file name.
    
    Default value: {app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    The following special variables can be customized:
    - *app_id*: application ID
    - *record_format*: recording format
    - *stream*: stream name
    - *file_start_time*: file generation time
  hls_config.record_slice_duration
    integer    TS slice duration for HLS recording, which is optional.
    
    The value ranges from 2 to 60. The default value is 10.
    
    Unit: second
  hls_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining HLS chunks. If the stream interruption duration exceeds this threshold, a new file will be generated.
    
    The value ranges from -1 to 300. The default value is 0.
    
    Unit: second
    
    If the value is set to **0**, a new file will be generated once the stream is interrupted.
    - If the value is set to **-1**, the stream is appended to the original file after the stream is resumed (the interval does not exceed 30 days).
  mp4_config.record_cycle
    integer    Duration of periodic recording.
    
    Value range: [60, 10800].
    
    Unit: second
  mp4_config.record_prefix
    string    Prefix of the recording file containing the path and file name.
    
    Default value: {app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    The following special variables can be customized:
    - *app_id*: application ID
    - *record_format*: recording format
    - *stream*: stream name
    - *file_start_time*: file generation time
  mp4_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining MP4 chunks. If the stream interruption duration exceeds this threshold, a new file will be generated.
    
    The value ranges from 0 to 300. The default value is 0.
    
    Unit: second
    
    If the value is set to **0**, a new file will be generated once the stream is interrupted.
  create_time
    string    Creation time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "123456abc",
  "create_time": "2006-01-02T15:04:05.075Z",
  "mp4_config": {
    "record_cycle": 60,
    "record_max_duration_to_merge_file": 0
  },
  "obs_addr": {
    "bucket": "obsName",
    "location": "cn-north-4",
    "object": "Record/",
    "project_id": "ad7456ce8ef89adf567"
  },
  "record_formats": [
    "MP4"
  ],
  "rule_id": "456789abc",
  "update_time": "2006-01-02T15:04:05.075Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
