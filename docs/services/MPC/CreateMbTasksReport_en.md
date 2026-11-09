# CreateMbTasksReport

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/mediabox/tasks/report`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --parameter.metadata.audio.[N].bitrate
    optional    integer    body    Audio bitrate, in kbit/s
  --parameter.metadata.audio.[N].bitrate_bps
    optional    integer    body    Audio bitrate, in bit/s
  --parameter.metadata.audio.[N].channels
    optional    integer    body    Number of audio channels
  --parameter.metadata.audio.[N].codec
    optional    string    body    Audio codec
  --parameter.metadata.audio.[N].duration
    optional    string    body    Video stream duration.unit:Second
  --parameter.metadata.audio.[N].duration_ms
    optional    string    body    Video stream duration.unit:millisecond
  --parameter.metadata.audio.[N].embed_video
    optional    integer    body    -
  --parameter.metadata.audio.[N].file_size
    optional    integer    body    -
  --parameter.metadata.audio.[N].language
    optional    string    body    Audio track language.
  --parameter.metadata.audio.[N].sample
    optional    integer    body    Audio sampling rate
  --parameter.metadata.audio.[N].sky_switch
    optional    integer    body    Whether up-firing audio is enabled.
  --parameter.metadata.audio.[N].volume
    optional    string    body    -
  --parameter.metadata.audio.[N].volume_adjust
    optional    string    body    -
  --parameter.metadata.bitrate
    optional    integer    body    Total bitrate. Unit: bit/s.
  --parameter.metadata.duration
    optional    integer    body    Video duration
    Unit: s
  --parameter.metadata.duration_ms
    optional    number    body    Video duration (unit: second), with decimal places.
  --parameter.metadata.format
    optional    string    body    File container format
  --parameter.metadata.md5
    optional    string    body    The MD5 value of the video.
  --parameter.metadata.size
    optional    integer    body    File size
  --parameter.metadata.video.[N].bitrate
    optional    integer    body    Video bitrate, in kbit/s
  --parameter.metadata.video.[N].bitrate_bps
    optional    integer    body    Video bitrate, in bit/s
  --parameter.metadata.video.[N].codec
    optional    string    body    Video codec
  --parameter.metadata.video.[N].duration
    optional    string    body    Video stream duration.unit:Second
  --parameter.metadata.video.[N].duration_ms
    optional    string    body    Video stream duration.unit:millisecond
  --parameter.metadata.video.[N].dynamic_range
    optional    string    body    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  --parameter.metadata.video.[N].frame_rate
    optional    integer    body    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --parameter.metadata.video.[N].height
    optional    integer    body    Video height
  --parameter.metadata.video.[N].peak_bitrate
    optional    integer    body    -
  --parameter.metadata.video.[N].rotate
    optional    number    body    The angle to choose when shooting video.unit:degree
  --parameter.metadata.video.[N].width
    optional    integer    body    Video width
  --parameter.output_filename
    optional    string    body    -
  --parameter.status_description
    optional    string    body    -
  --retry
    optional    boolean    body    -
  --status
    optional    string    body    -
  --task_id
    optional    string    body    -
  --task_name
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateMbTasksReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateMbTasksReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "parameter": {
      "metadata": {
        "audio": [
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
        "bitrate": 0,
        "duration": 0,
        "duration_ms": 0,
        "format": "string",
        "md5": "string",
        "size": 0,
        "video": [
          {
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
        ]
      },
      "output_filename": "string",
      "status_description": "string"
    },
    "retry": true,
    "status": "string",
    "task_id": "string",
    "task_name": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateMbTasksReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
