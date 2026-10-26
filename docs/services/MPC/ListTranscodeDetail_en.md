# ListTranscodeDetail



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/transcodings/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --x-vod-projectId
    optional    string    header    -
  --task_id
    optional    array<string>    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListTranscodeDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListTranscodeDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "task_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListTranscodeDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_array.[N].task_id
    string    -
  task_array.[N].status
    string    -
  task_array.[N].progress
    integer    Percentage of the task execution progress. Value range: [0, 100].
  task_array.[N].create_time
    string    -
  task_array.[N].start_time
    string    -
  task_array.[N].end_time
    string    -
  task_array.[N].input.bucket
    string    OBS bucket name
  task_array.[N].input.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].input.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].input.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].output.bucket
    string    OBS bucket name
  task_array.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].user_data
    string    -
  task_array.[N].audit_report.black_position
    string    Suspected black bar location. The parameter format is top:bottom:left:right.
  task_array.[N].output_url
    string    -
  task_array.[N].error_code
    string    -
  task_array.[N].description
    string    -
  task_array.[N].media_detail.features.[N]
    array<string>    -
  task_array.[N].media_detail.origin_para.duration
    integer    -
  task_array.[N].media_detail.origin_para.duration_ms
    integer    -
  task_array.[N].media_detail.origin_para.file_format
    string    -
  task_array.[N].media_detail.origin_para.video.width
    integer    Video width
  task_array.[N].media_detail.origin_para.video.height
    integer    Video height
  task_array.[N].media_detail.origin_para.video.bitrate
    integer    Video bitrate, in kbit/s
  task_array.[N].media_detail.origin_para.video.bitrate_bps
    integer    Video bitrate, in bit/s
  task_array.[N].media_detail.origin_para.video.frame_rate
    integer    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  task_array.[N].media_detail.origin_para.video.codec
    string    Video codec
  task_array.[N].media_detail.origin_para.video.dynamic_range
    string    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  task_array.[N].media_detail.origin_para.video.peak_bitrate
    integer    -
  task_array.[N].media_detail.origin_para.video.duration
    string    Video stream duration.unit:Second
  task_array.[N].media_detail.origin_para.video.duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].media_detail.origin_para.video.rotate
    number    The angle to choose when shooting video.unit:degree
  task_array.[N].media_detail.origin_para.audio.language
    string    Audio track language.
  task_array.[N].media_detail.origin_para.audio.codec
    string    Audio codec
  task_array.[N].media_detail.origin_para.audio.sample
    integer    Audio sampling rate
  task_array.[N].media_detail.origin_para.audio.channels
    integer    Number of audio channels
  task_array.[N].media_detail.origin_para.audio.sky_switch
    integer    Whether up-firing audio is enabled.
  task_array.[N].media_detail.origin_para.audio.bitrate
    integer    Audio bitrate, in kbit/s
  task_array.[N].media_detail.origin_para.audio.bitrate_bps
    integer    Audio bitrate, in bit/s
  task_array.[N].media_detail.origin_para.audio.volume_adjust
    string    -
  task_array.[N].media_detail.origin_para.audio.volume
    string    -
  task_array.[N].media_detail.origin_para.audio.file_size
    integer    -
  task_array.[N].media_detail.origin_para.audio.duration
    string    Video stream duration.unit:Second
  task_array.[N].media_detail.origin_para.audio.duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].media_detail.origin_para.audio.embed_video
    integer    -
  task_array.[N].media_detail.output_video_paras.[N].template_id
    integer    -
  task_array.[N].media_detail.output_video_paras.[N].size
    integer    -
  task_array.[N].media_detail.output_video_paras.[N].pack
    string    -
  task_array.[N].media_detail.output_video_paras.[N].video.width
    integer    Video width
  task_array.[N].media_detail.output_video_paras.[N].video.height
    integer    Video height
  task_array.[N].media_detail.output_video_paras.[N].video.bitrate
    integer    Video bitrate, in kbit/s
  task_array.[N].media_detail.output_video_paras.[N].video.bitrate_bps
    integer    Video bitrate, in bit/s
  task_array.[N].media_detail.output_video_paras.[N].video.frame_rate
    integer    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  task_array.[N].media_detail.output_video_paras.[N].video.codec
    string    Video codec
  task_array.[N].media_detail.output_video_paras.[N].video.dynamic_range
    string    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  task_array.[N].media_detail.output_video_paras.[N].video.peak_bitrate
    integer    -
  task_array.[N].media_detail.output_video_paras.[N].video.duration
    string    Video stream duration.unit:Second
  task_array.[N].media_detail.output_video_paras.[N].video.duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].media_detail.output_video_paras.[N].video.rotate
    number    The angle to choose when shooting video.unit:degree
  task_array.[N].media_detail.output_video_paras.[N].audio.language
    string    Audio track language.
  task_array.[N].media_detail.output_video_paras.[N].audio.codec
    string    Audio codec
  task_array.[N].media_detail.output_video_paras.[N].audio.sample
    integer    Audio sampling rate
  task_array.[N].media_detail.output_video_paras.[N].audio.channels
    integer    Number of audio channels
  task_array.[N].media_detail.output_video_paras.[N].audio.sky_switch
    integer    Whether up-firing audio is enabled.
  task_array.[N].media_detail.output_video_paras.[N].audio.bitrate
    integer    Audio bitrate, in kbit/s
  task_array.[N].media_detail.output_video_paras.[N].audio.bitrate_bps
    integer    Audio bitrate, in bit/s
  task_array.[N].media_detail.output_video_paras.[N].audio.volume_adjust
    string    -
  task_array.[N].media_detail.output_video_paras.[N].audio.volume
    string    -
  task_array.[N].media_detail.output_video_paras.[N].audio.file_size
    integer    -
  task_array.[N].media_detail.output_video_paras.[N].audio.duration
    string    Video stream duration.unit:Second
  task_array.[N].media_detail.output_video_paras.[N].audio.duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].media_detail.output_video_paras.[N].audio.embed_video
    integer    -
  task_array.[N].media_detail.output_video_paras.[N].file_name
    string    -
  task_array.[N].media_detail.output_video_paras.[N].manifest_name
    string    Independent MPD index file name
  task_array.[N].media_detail.output_video_paras.[N].conver_duration
    number    -
  task_array.[N].media_detail.output_video_paras.[N].error.code
    string    Error code
  task_array.[N].media_detail.output_video_paras.[N].error.msg
    string    Error description
  task_array.[N].media_detail.replace_sub_index.[N]
    array<string>    Subindex file to be replaced
  task_array.[N].media_detail.output_thumbnail_para.total_pictures
    integer    -
  task_array.[N].media_detail.output_thumbnail_para.width
    integer    -
  task_array.[N].media_detail.output_thumbnail_para.height
    integer    -
  task_array.[N].media_detail.output_thumbnail_para.file_name
    string    -
  task_array.[N].media_detail.output_thumbnail_para.output.bucket
    string    OBS bucket name
  task_array.[N].media_detail.output_thumbnail_para.output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].media_detail.output_thumbnail_para.output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].media_detail.output_thumbnail_para.output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].media_detail.output_watermark_paras.time_duration
    integer    -
  task_array.[N].media_detail.metadata.[N].name
    string    name of metadata
  task_array.[N].media_detail.metadata.[N].value
    string    value of metadata
  task_array.[N].xcode_error.error_code
    string    Error code
  task_array.[N].xcode_error.error_msg
    string    Error description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_array": [
    {
      "audit_report": {
        "black_position": "string"
      },
      "create_time": "string",
      "description": "string",
      "end_time": "string",
      "error_code": "string",
      "input": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "media_detail": {
        "features": [
          "string"
        ],
        "metadata": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "origin_para": {
          "audio": {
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
          },
          "duration": 0,
          "duration_ms": 0,
          "file_format": "string",
          "video": {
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
        "output_thumbnail_para": {
          "file_name": "string",
          "height": 0,
          "output": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "total_pictures": 0,
          "width": 0
        },
        "output_video_paras": [
          {
            "audio": {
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
            },
            "conver_duration": 0,
            "error": {
              "code": "string",
              "msg": "string"
            },
            "file_name": "string",
            "manifest_name": "string",
            "pack": "string",
            "size": 0,
            "template_id": 0,
            "video": {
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
          }
        ],
        "output_watermark_paras": {
          "time_duration": 0
        },
        "replace_sub_index": [
          "string"
        ]
      },
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "output_url": "string",
      "progress": 0,
      "start_time": "string",
      "status": "NO_TASK",
      "task_id": "string",
      "user_data": "string",
      "xcode_error": {
        "error_code": "string",
        "error_msg": "string"
      }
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
