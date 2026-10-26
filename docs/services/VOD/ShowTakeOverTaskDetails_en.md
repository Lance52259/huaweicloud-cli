# ShowTakeOverTaskDetails

Queries details about an OBS inventory hosting task

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/obs/host/stock/task/details`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --task_id
    required    string    query    Task ID.
  --page
    optional    integer    query    Page number. The default value is 0.
  --size
    optional    integer    query    Number of records on each page.
    
    The value defaults to 10 and ranges from 1 to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ShowTakeOverTaskDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ShowTakeOverTaskDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ShowTakeOverTaskDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of tasks
  task_id
    string    Task ID
  task_status
    string    Task status
  assets.[N].asset_id
    string    Media file ID.
  assets.[N].asset_status
    string    Media file status
    - CREATING: The file is being uploaded.
    - FAILED: Upload failed.
    - CREATED: The file has been uploaded.
    - PUBLISHED: The file has been published.
    - DELETED: The file has been deleted.
  assets.[N].transcode_status
    string    Transcoding status.
    - UN_TRANSCODE: The file has not been transcoded.
    - WAITING_TRANSCODE: The file is to be transcoded.
    - TRANSCODING: The file is being transcoded.
    - TRANSCODE_SUCCEED: Transcoding succeeded.
    - TRANSCODE_FAILED: Transcoding failed.
  assets.[N].base_info.title
    string    Media file title.
    
    The value is UTF-8-encoded and contains a maximum of 128 characters.
  assets.[N].base_info.video_name
    string    Media file name
  assets.[N].base_info.description
    string    Media file description.
    
    The value contains a maximum of 1024 characters.
  assets.[N].base_info.category_id
    integer    Media file category ID.
  assets.[N].base_info.category_name
    string    Media file category name.
  assets.[N].base_info.create_time
    string    Time when the media file was created.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  assets.[N].base_info.last_modified
    string    Time when the media file was last modified.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  assets.[N].base_info.video_type
    string    Audio/Video file type
    
    Possible values:
    - Video files: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, and MKV
    - Audio files: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
  assets.[N].base_info.tags
    string    Media file label.
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  assets.[N].base_info.meta_data.pack_type
    string    Video packaging format
    
    Possible values:
    - MP4
    - TS
    - MOV
    - MXF
    - MPG
    - FLV
    - WMV
    - MP3
    - WMA
    - APE
    - FLAC
    - AAC
    - AC3
    - MMF
    - AMR
    - M4A
    - M4R
    - OGG
    - WAV
    - WV
    - MP2
    - AVI
    - F4V
    - M4V
    - MPEG
    - HLS
    - DASH
  assets.[N].base_info.meta_data.codec
    string    Video codec
    
    Possible values:
    - MPEG-2
    - MPEG-4
    - H.264
    - H.265
    - WMV
    - Vorbis
    - AAC
    - AC-3
    - AMR
    - APE
    - FLAC
    - MP3
    - MP2
    - WMA
    - PCM
    - ADPCM
    - WavPack
  assets.[N].base_info.meta_data.audio_codec
    string    Audio encoding format.
    Note: This parameter is available only for media asset metadata and transcoded outputs created after January 01, 2025.
  assets.[N].base_info.meta_data.duration
    integer    Video duration, in second.
    
    If the original video duration is not an integer, the value of this field is rounded down.
    If the original video duration is less than 1 second, the value of this field is 1.
  assets.[N].base_info.meta_data.duration_ms
    integer    Video duration, in milliseconds.
  assets.[N].base_info.meta_data.video_size
    integer    Video file size
    
    Unit: byte
  assets.[N].base_info.meta_data.width
    integer    Video width, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 3840
    - Possible values for H.265: a multiple of 4 between 320 and 3840
  assets.[N].base_info.meta_data.hight
    integer    Video height, in pixels. This parameter Deprecated, use height parameter instead.
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  assets.[N].base_info.meta_data.height
    integer    Video height, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  assets.[N].base_info.meta_data.bit_rate
    integer    Average video bitrate
  assets.[N].base_info.meta_data.frame_rate
    integer    Frame rate, in FPS
    
    Possible values:
    - FRAMERATE_AUTO = 1,
    - FRAMERATE_10 = 2,
    - FRAMERATE_15 = 3,
    - FRAMERATE_2397 = 4, // 23.97 fps
    - FRAMERATE_24 = 5,
    - FRAMERATE_25 = 6,
    - FRAMERATE_2997 = 7, // 29.97 fps
    - FRAMERATE_30 = 8,
    - FRAMERATE_50 = 9,
    - FRAMERATE_60 = 10
    
    Default value: 1
    
    Unit: FPS
  assets.[N].base_info.meta_data.quality
    string    Definition
    
    Possible values:
    - FULL_HD: ultra-high-definition (UHD)
    - HD: high definition (HD)
    - SD: standard definition (SD)
    - FLUENT: smooth
    - AD: adaptive
    - 2K
    - 4K
  assets.[N].base_info.meta_data.audio_channels
    integer    Number of audio channels.
  assets.[N].base_info.video_url
    string    URL for accessing the original video file.
  assets.[N].base_info.sign_url
    string    Temporary access URL of the original video file stored in OBS. This parameter is valid only for the media file details API.
  assets.[N].base_info.cover_info_array.[N].cover_url
    string    URL for downloading the thumbnail file
  assets.[N].base_info.subtitle_info.[N].url
    string    URL for downloading the subtitle file
  assets.[N].base_info.subtitle_info.[N].id
    integer    Subtitle file ID
  assets.[N].base_info.subtitle_info.[N].type
    string    Subtitle file type
  assets.[N].base_info.subtitle_info.[N].language
    string    Subtitle file language
  assets.[N].base_info.source_path.bucket
    string    OBS bucket name.
  assets.[N].base_info.source_path.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  assets.[N].base_info.source_path.object
    string    File path
  assets.[N].base_info.output_path.bucket
    string    OBS bucket name.
  assets.[N].base_info.output_path.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  assets.[N].base_info.output_path.object
    string    File path
  assets.[N].transcode_info.template_group_name
    string    Transcoding template group name
  assets.[N].transcode_info.output.[N].play_type
    string    Protocol type.
    
    Possible values:
    - hls
    - dash
    - mp4
  assets.[N].transcode_info.output.[N].url
    string    Strreaming URL.
  assets.[N].transcode_info.output.[N].group_id
    string    Transcoding group ID.
  assets.[N].transcode_info.output.[N].group_name
    string    Transcoding group name.
  assets.[N].transcode_info.output.[N].encrypted
    integer    Whether the stream is encrypted
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
  assets.[N].transcode_info.output.[N].quality
    string    Definition
    
    Possible values:
    - FLUENT: smooth
    - SD: standard definition (SD)
    - HD: high definition (HD)
    - FULL_HD: ultra-high-definition (UHD)
  assets.[N].transcode_info.output.[N].meta_data.pack_type
    string    Video packaging format
    
    Possible values:
    - MP4
    - TS
    - MOV
    - MXF
    - MPG
    - FLV
    - WMV
    - MP3
    - WMA
    - APE
    - FLAC
    - AAC
    - AC3
    - MMF
    - AMR
    - M4A
    - M4R
    - OGG
    - WAV
    - WV
    - MP2
    - AVI
    - F4V
    - M4V
    - MPEG
    - HLS
    - DASH
  assets.[N].transcode_info.output.[N].meta_data.codec
    string    Video codec
    
    Possible values:
    - MPEG-2
    - MPEG-4
    - H.264
    - H.265
    - WMV
    - Vorbis
    - AAC
    - AC-3
    - AMR
    - APE
    - FLAC
    - MP3
    - MP2
    - WMA
    - PCM
    - ADPCM
    - WavPack
  assets.[N].transcode_info.output.[N].meta_data.audio_codec
    string    Audio encoding format.
    Note: This parameter is available only for media asset metadata and transcoded outputs created after January 01, 2025.
  assets.[N].transcode_info.output.[N].meta_data.duration
    integer    Video duration, in second.
    
    If the original video duration is not an integer, the value of this field is rounded down.
    If the original video duration is less than 1 second, the value of this field is 1.
  assets.[N].transcode_info.output.[N].meta_data.duration_ms
    integer    Video duration, in milliseconds.
  assets.[N].transcode_info.output.[N].meta_data.video_size
    integer    Video file size
    
    Unit: byte
  assets.[N].transcode_info.output.[N].meta_data.width
    integer    Video width, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 3840
    - Possible values for H.265: a multiple of 4 between 320 and 3840
  assets.[N].transcode_info.output.[N].meta_data.hight
    integer    Video height, in pixels. This parameter Deprecated, use height parameter instead.
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  assets.[N].transcode_info.output.[N].meta_data.height
    integer    Video height, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  assets.[N].transcode_info.output.[N].meta_data.bit_rate
    integer    Average video bitrate
  assets.[N].transcode_info.output.[N].meta_data.frame_rate
    integer    Frame rate, in FPS
    
    Possible values:
    - FRAMERATE_AUTO = 1,
    - FRAMERATE_10 = 2,
    - FRAMERATE_15 = 3,
    - FRAMERATE_2397 = 4, // 23.97 fps
    - FRAMERATE_24 = 5,
    - FRAMERATE_25 = 6,
    - FRAMERATE_2997 = 7, // 29.97 fps
    - FRAMERATE_30 = 8,
    - FRAMERATE_50 = 9,
    - FRAMERATE_60 = 10
    
    Default value: 1
    
    Unit: FPS
  assets.[N].transcode_info.output.[N].meta_data.quality
    string    Definition
    
    Possible values:
    - FULL_HD: ultra-high-definition (UHD)
    - HD: high definition (HD)
    - SD: standard definition (SD)
    - FLUENT: smooth
    - AD: adaptive
    - 2K
    - 4K
  assets.[N].transcode_info.output.[N].meta_data.audio_channels
    integer    Number of audio channels.
  assets.[N].transcode_info.exec_desc
    string    Execution description
  assets.[N].transcode_info.transcode_status
    string    Transcoding status.
    
    Possible values:
    - UN_TRANSCODE: The file has not been transcoded.
    - WAITING_TRANSCODE: The file is to be transcoded.
    - TRANSCODING: The file is being transcoded.
    - TRANSCODE_SUCCEED: Transcoding succeeded.
    - TRANSCODE_FAILED: Transcoding failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assets": [],
  "task_id": "973",
  "task_status": "SUCCEED",
  "total": 0
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
