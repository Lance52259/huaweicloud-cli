# CreateCtmCallBack

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/ctm/notification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --status
    required    string    body    -
  --task_id
    required    integer    body    -
  --type
    required    string    body    -
  --bill.features.[N]
    optional    array<string>    body    -
  --bill.origin_para.audio.bitrate
    optional    integer    body    Audio bitrate, in kbit/s
  --bill.origin_para.audio.bitrate_bps
    optional    integer    body    Audio bitrate, in bit/s
  --bill.origin_para.audio.channels
    optional    integer    body    Number of audio channels
  --bill.origin_para.audio.codec
    optional    string    body    Audio codec
  --bill.origin_para.audio.duration
    optional    string    body    Video stream duration.unit:Second
  --bill.origin_para.audio.duration_ms
    optional    string    body    Video stream duration.unit:millisecond
  --bill.origin_para.audio.embed_video
    optional    integer    body    -
  --bill.origin_para.audio.file_size
    optional    integer    body    -
  --bill.origin_para.audio.language
    optional    string    body    Audio track language.
  --bill.origin_para.audio.sample
    optional    integer    body    Audio sampling rate
  --bill.origin_para.audio.sky_switch
    optional    integer    body    Whether up-firing audio is enabled.
  --bill.origin_para.audio.volume
    optional    string    body    -
  --bill.origin_para.audio.volume_adjust
    optional    string    body    -
  --bill.origin_para.duration
    optional    integer    body    -
  --bill.origin_para.duration_ms
    optional    integer    body    -
  --bill.origin_para.file_format
    optional    string    body    -
  --bill.origin_para.size
    optional    integer    body    -
  --bill.origin_para.video.bitrate
    optional    integer    body    Video bitrate, in kbit/s
  --bill.origin_para.video.bitrate_bps
    optional    integer    body    Video bitrate, in bit/s
  --bill.origin_para.video.codec
    optional    string    body    Video codec
  --bill.origin_para.video.duration
    optional    string    body    Video stream duration.unit:Second
  --bill.origin_para.video.duration_ms
    optional    string    body    Video stream duration.unit:millisecond
  --bill.origin_para.video.dynamic_range
    optional    string    body    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  --bill.origin_para.video.frame_rate
    optional    integer    body    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --bill.origin_para.video.height
    optional    integer    body    Video height
  --bill.origin_para.video.peak_bitrate
    optional    integer    body    -
  --bill.origin_para.video.rotate
    optional    number    body    The angle to choose when shooting video.unit:degree
  --bill.origin_para.video.width
    optional    integer    body    Video width
  --bill.output_convert_para.[N].duration
    optional    integer    body    -
  --bill.output_convert_para.[N].file_size
    optional    integer    body    -
  --bill.output_crop_para.position
    optional    string    body    -
  --bill.output_crop_para.suspected_black_border
    optional    string    body    -
  --bill.output_thumbnail_para.file_name
    optional    string    body    -
  --bill.output_thumbnail_para.height
    optional    integer    body    -
  --bill.output_thumbnail_para.total_pictures
    optional    integer    body    -
  --bill.output_thumbnail_para.width
    optional    integer    body    -
  --bill.output_video_paras.[N].audio.bitrate
    optional    integer    body    Audio bitrate, in kbit/s
  --bill.output_video_paras.[N].audio.bitrate_bps
    optional    integer    body    Audio bitrate, in bit/s
  --bill.output_video_paras.[N].audio.channels
    optional    integer    body    Number of audio channels
  --bill.output_video_paras.[N].audio.codec
    optional    string    body    Audio codec
  --bill.output_video_paras.[N].audio.duration
    optional    string    body    Video stream duration.unit:Second
  --bill.output_video_paras.[N].audio.duration_ms
    optional    string    body    Video stream duration.unit:millisecond
  --bill.output_video_paras.[N].audio.embed_video
    optional    integer    body    -
  --bill.output_video_paras.[N].audio.file_size
    optional    integer    body    -
  --bill.output_video_paras.[N].audio.language
    optional    string    body    Audio track language.
  --bill.output_video_paras.[N].audio.sample
    optional    integer    body    Audio sampling rate
  --bill.output_video_paras.[N].audio.sky_switch
    optional    integer    body    Whether up-firing audio is enabled.
  --bill.output_video_paras.[N].audio.volume
    optional    string    body    -
  --bill.output_video_paras.[N].audio.volume_adjust
    optional    string    body    -
  --bill.output_video_paras.[N].conver_duration
    optional    number    body    -
  --bill.output_video_paras.[N].error.code
    optional    string    body    -
  --bill.output_video_paras.[N].error.msg
    optional    string    body    -
  --bill.output_video_paras.[N].file_name
    optional    string    body    -
  --bill.output_video_paras.[N].manifest_name
    optional    string    body    Independent MPD index file name
  --bill.output_video_paras.[N].pack
    optional    string    body    -
  --bill.output_video_paras.[N].size
    optional    integer    body    -
  --bill.output_video_paras.[N].template_id
    optional    integer    body    -
  --bill.output_video_paras.[N].video.bitrate
    optional    integer    body    Video bitrate, in kbit/s
  --bill.output_video_paras.[N].video.bitrate_bps
    optional    integer    body    Video bitrate, in bit/s
  --bill.output_video_paras.[N].video.codec
    optional    string    body    Video codec
  --bill.output_video_paras.[N].video.duration
    optional    string    body    Video stream duration.unit:Second
  --bill.output_video_paras.[N].video.duration_ms
    optional    string    body    Video stream duration.unit:millisecond
  --bill.output_video_paras.[N].video.dynamic_range
    optional    string    body    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  --bill.output_video_paras.[N].video.frame_rate
    optional    integer    body    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --bill.output_video_paras.[N].video.height
    optional    integer    body    Video height
  --bill.output_video_paras.[N].video.peak_bitrate
    optional    integer    body    -
  --bill.output_video_paras.[N].video.rotate
    optional    number    body    The angle to choose when shooting video.unit:degree
  --bill.output_video_paras.[N].video.width
    optional    integer    body    Video width
  --bill.output_watermark_paras.[N].time_duration
    optional    integer    body    -
  --bill.replace_sub_index.[N]
    optional    array<string>    body    Subindex file to be replaced
  --bill.second_process.cuva.input_url
    optional    string    body    -
  --bill.second_process.video_enhance.input_url
    optional    string    body    -
  --error.code
    optional    string    body    -
  --error.msg
    optional    string    body    -
  --output_url
    optional    string    body    -
  --time_spend.doing
    optional    integer    body    -
  --time_spend.waiting
    optional    integer    body    -
  --tips.[N].code
    optional    string    body    -
  --tips.[N].msg
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateCtmCallBack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateCtmCallBack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bill": {
      "features": [
        {}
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
        "size": 0,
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
      "output_convert_para": [
        {
          "duration": 0,
          "file_size": 0
        }
      ],
      "output_crop_para": {
        "position": "string",
        "suspected_black_border": "string"
      },
      "output_thumbnail_para": {
        "file_name": "string",
        "height": 0,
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
      "output_watermark_paras": [
        {
          "time_duration": 0
        }
      ],
      "replace_sub_index": [
        {}
      ],
      "second_process": {
        "cuva": {
          "input_url": "string"
        },
        "video_enhance": {
          "input_url": "string"
        }
      }
    },
    "error": {
      "code": "string",
      "msg": "string"
    },
    "output_url": "string",
    "status": "string",
    "task_id": 0,
    "time_spend": {
      "doing": 0,
      "waiting": 0
    },
    "tips": [
      {
        "code": "string",
        "msg": "string"
      }
    ],
    "type": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateCtmCallBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
