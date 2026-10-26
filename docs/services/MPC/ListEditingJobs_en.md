# ListEditingJobs

Query the status of the editing task.

- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v2/{{project_id}}/editing/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    array<string>    query    task ID. Up to 10 at a time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListEditingJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListEditingJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListEditingJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_array.[N].job_id
    string    task ID
  job_array.[N].status
    string    Task execution status, WAITING: waiting to start PROCESSING: processing
    SUCCEEDED: The processing was successful. FAILED: Processing failed.
  job_array.[N].error_code
    string    The return code of the task.
  job_array.[N].exec_description
    string    processing information.
  job_array.[N].description
    string    processing information.
  job_array.[N].progress
    integer    Task execution progress percentage, value range: [0, 100].
  job_array.[N].create_time
    string    Cutting and stitching task creation time format yyyyMMddHHmmss must be UTC time independent of time zone
  job_array.[N].start_time
    string    Cutting and splicing task start time Format yyyyMMddHHmmss Must be UTC time independent of time zone
  job_array.[N].end_time
    string    End time of cutting and splicing task format yyyyMMddHHmmss must be UTC time independent of time zone
  job_array.[N].metadata.[N].name
    string    name of metadata
  job_array.[N].metadata.[N].value
    string    value of metadata
  job_array.[N].user_data
    string    user defined data
  job_array.[N].output.bucket
    string    OBS bucket name
  job_array.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  job_array.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  job_array.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  job_array.[N].editing_output.duration
    integer    Output film source duration in seconds
  job_array.[N].editing_output.format
    string    output package format
  job_array.[N].editing_output.size
    integer    Media file size, unit: KByte.
  job_array.[N].editing_output.size_byte
    integer    Media file size, unit: Byte.
  job_array.[N].editing_output.video_info.width
    integer    video width
  job_array.[N].editing_output.video_info.height
    integer    video height
  job_array.[N].editing_output.video_info.bitrate
    integer    Video bit rate, unit: kbit/s
  job_array.[N].editing_output.video_info.bitrate_bps
    integer    Video bit rate, unit: bit/s
  job_array.[N].editing_output.video_info.frame_rate
    integer    Output frame rate.
  job_array.[N].editing_output.video_info.codec
    string    video encoding format
  job_array.[N].editing_output.audio_info.[N].codec
    string    Audio encoding format
  job_array.[N].editing_output.audio_info.[N].sample
    integer    audio sample rate
  job_array.[N].editing_output.audio_info.[N].channels
    integer    audio channel
  job_array.[N].editing_output.audio_info.[N].bitrate
    integer    Audio bit rate, unit: kbit/s
  job_array.[N].editing_output.audio_info.[N].bitrate_bps
    integer    Audio bit rate, unit: bit/s
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_array": [
    {
      "create_time": "string",
      "description": "string",
      "editing_output": {
        "audio_info": [
          {
            "bitrate": 0,
            "bitrate_bps": 0,
            "channels": 0,
            "codec": "string",
            "sample": 0
          }
        ],
        "duration": 0,
        "format": "string",
        "size": 0,
        "size_byte": 0,
        "video_info": {
          "bitrate": 0,
          "bitrate_bps": 0,
          "codec": "string",
          "frame_rate": 0,
          "height": 0,
          "width": 0
        }
      },
      "end_time": "string",
      "error_code": "string",
      "exec_description": "string",
      "job_id": "string",
      "metadata": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "progress": 0,
      "start_time": "string",
      "status": "string",
      "user_data": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
