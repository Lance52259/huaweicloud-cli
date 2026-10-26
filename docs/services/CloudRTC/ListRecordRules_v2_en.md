# ListRecordRules

This API is used to list recording rules.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/apps/{{app_id}}/record-rules`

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
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Start number of the query result, indicating the page number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListRecordRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListRecordRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "app_id": "value"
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
hcloud CloudRTC ListRecordRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].rule_id
    string    Rule ID, which is returned by the server. This parameter does not need to be carried during rule creation or modification.
  rules.[N].app_id
    string    Application ID.
  rules.[N].obs_addr.location
    string    ID of the region where the OBS bucket resides.
  rules.[N].obs_addr.project_id
    string    Project ID of the region where the OBS bucket resides.
  rules.[N].obs_addr.bucket
    string    OBS bucket name.
  rules.[N].obs_addr.object
    string    OBS object path, which complies with the OBS Object definition. If this parameter is left empty, recordings will be saved to the root directory.
  rules.[N].record_formats.[N]
    array<string>    Recording format: HLS or MP4.
  rules.[N].hls_config.record_cycle
    integer    Duration of periodic recording.
    
    Value range: [60,43200] or 0. If the value is 0, the entire stream is recorded as a file.
    
    Unit: second
  rules.[N].hls_config.record_prefix
    string    Prefix of the M3U8 recording file containing the path and file name.
    
    Default value: {app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    The following special variables can be customized:
    - *app_id*: application ID
    - *record_format*: recording format
    - *stream*: stream name
    - *file_start_time*: file generation time
  rules.[N].hls_config.record_slice_duration
    integer    TS slice duration for HLS recording, which is optional.
    
    The value ranges from 2 to 60. The default value is 10.
    
    Unit: second
  rules.[N].hls_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining HLS chunks. If the stream interruption duration exceeds this threshold, a new file will be generated.
    
    The value ranges from -1 to 300. The default value is 0.
    
    Unit: second
    
    If the value is set to **0**, a new file will be generated once the stream is interrupted.
    - If the value is set to **-1**, the stream is appended to the original file after the stream is resumed (the interval does not exceed 30 days).
  rules.[N].mp4_config.record_cycle
    integer    Duration of periodic recording.
    
    Value range: [60, 10800].
    
    Unit: second
  rules.[N].mp4_config.record_prefix
    string    Prefix of the recording file containing the path and file name.
    
    Default value: {app_id}/{record_format}/{stream}\_{file_start_time}/{stream}\_{file_start_time}
    
    The following special variables can be customized:
    - *app_id*: application ID
    - *record_format*: recording format
    - *stream*: stream name
    - *file_start_time*: file generation time
  rules.[N].mp4_config.record_max_duration_to_merge_file
    integer    Interval threshold for combining MP4 chunks. If the stream interruption duration exceeds this threshold, a new file will be generated.
    
    The value ranges from 0 to 300. The default value is 0.
    
    Unit: second
    
    If the value is set to **0**, a new file will be generated once the stream is interrupted.
  rules.[N].create_time
    string    Creation time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  rules.[N].update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "app_id": "123456789abcdefghijklmno",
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
  ]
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
