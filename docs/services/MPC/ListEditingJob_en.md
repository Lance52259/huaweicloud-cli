# ListEditingJob

Querying the Status of a Clip Task

- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/editing/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --x-language
    optional    string    header    Client language.
  --end_time
    optional    string    query    End time, in yyyymmddhhmmss format. The value must be a UTC time irrelevant to the time zone. This parameter is invalid when task_id is specified.
  --job_id
    optional    array<string>    query    Task ID. A maximum of 10 task IDs can be configured at a time.
  --page
    optional    integer    query    Indicates the pagination number. This parameter is invalid when task_id is specified.
    
    Default value: 0.
  --size
    optional    integer    query    Number of records on each page. This parameter is invalid when task_id is specified.
    
    Value range: [1, 100].
    
    Default value: 10.
  --start_time
    optional    string    query    Start time, in yyyymmddhhmmss format. The value must be a UTC time irrelevant to the time zone. This parameter is invalid when task_id is specified.
  --status
    optional    string    query    Task execution status.
    
    The options are as follows:
    - INIT: initial state
    - Waiting: to be started
    - PREPROCESSING: Processing
    - SUCCEED: The processing is successful.
    - Failed: The processing fails.
    - CANCELED: canceled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListEditingJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListEditingJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "job_id": [
      "value1"
    ],
    "page": 1,
    "size": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListEditingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of tasks
  jobs.[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "create_time": "string",
      "description": "string",
      "edit_task_req": "string",
      "edit_type": [
        "string"
      ],
      "end_time": "string",
      "error_code": "string",
      "job_id": "string",
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "output_file_info": [
        {
          "exec_description": "string",
          "meta_data": {
            "audio_info": [
              {
                "bitrate": 0,
                "bitrate_bps": 0,
                "channels": 0,
                "codec": "string",
                "duration": "string",
                "duration_ms": "string",
                "embed_video": 0,
                "file_size": 0,
                "language": "string",
                "sample": 0,
                "sky_switch": 0,
                "volume": "string",
                "volume_adjust": "up"
              }
            ],
            "duration": 0,
            "duration_ms": 0,
            "format": "string",
            "manifest_name": "string",
            "md5": "string",
            "size": 0,
            "video_info": {
              "bitrate": 0,
              "bitrate_bps": 0,
              "codec": "string",
              "duration": "string",
              "duration_ms": "string",
              "dynamic_range": "SDR",
              "frame_rate": 0,
              "height": 0,
              "peak_bitrate": 0,
              "rotate": 0,
              "width": 0
            }
          },
          "output_file_name": "string"
        }
      ],
      "start_time": "string",
      "status": "string",
      "task_id": "string",
      "user_data": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
