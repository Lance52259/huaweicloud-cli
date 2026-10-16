# ShowTakeOverAssetDetails

Queries details about a media file hosted by OBS

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/obs/host/task/details`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --source_bucket
    required    string    query    Bucket where the input media file is stored
  --source_object
    required    string    query    objectKey of the input media file
```

## Examples

```bash
hcloud VOD ShowTakeOverAssetDetails --cli-profile=profileName --project_id=value --source_bucket=value --source_object=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media file ID.
  asset_status
    string    Media file status
    - CREATING: The file is being uploaded.
    - FAILED: Upload failed.
    - CREATED: The file has been uploaded.
    - PUBLISHED: The file has been published.
    - DELETED: The file has been deleted.
  transcode_status
    string    Transcoding status.
    - UN_TRANSCODE: The file has not been transcoded.
    - WAITING_TRANSCODE: The file is to be transcoded.
    - TRANSCODING: The file is being transcoded.
    - TRANSCODE_SUCCEED: Transcoding succeeded.
    - TRANSCODE_FAILED: Transcoding failed.
  base_info.title
    string    Media file title.
    
    The value is UTF-8-encoded and contains a maximum of 128 characters.
  base_info.video_name
    string    Media file name
  base_info.description
    string    Media file description.
    
    The value contains a maximum of 1024 characters.
  base_info.category_id
    integer    Media file category ID.
  base_info.category_name
    string    Media file category name.
  base_info.create_time
    string    Time when the media file was created.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  base_info.last_modified
    string    Time when the media file was last modified.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  base_info.video_type
    string    Audio/Video file type
    
    Possible values:
    - Video files: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, and MKV
    - Audio files: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
  base_info.tags
    string    Media file label.
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  base_info.meta_data.pack_type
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
  base_info.meta_data.codec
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
  base_info.meta_data.audio_codec
    string    Audio encoding format.
    Note: This parameter is available only for media asset metadata and transcoded outputs created after January 01, 2025.
  base_info.meta_data.duration
    integer    Video duration, in second.
    
    If the original video duration is not an integer, the value of this field is rounded down.
    If the original video duration is less than 1 second, the value of this field is 1.
  base_info.meta_data.duration_ms
    integer    Video duration, in milliseconds.
  base_info.meta_data.video_size
    integer    Video file size
    
    Unit: byte
  base_info.meta_data.width
    integer    Video width, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 3840
    - Possible values for H.265: a multiple of 4 between 320 and 3840
  base_info.meta_data.hight
    integer    Video height, in pixels. This parameter Deprecated, use height parameter instead.
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  base_info.meta_data.height
    integer    Video height, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  base_info.meta_data.bit_rate
    integer    Average video bitrate
  base_info.meta_data.frame_rate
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
  base_info.meta_data.quality
    string    Definition
    
    Possible values:
    - FULL_HD: ultra-high-definition (UHD)
    - HD: high definition (HD)
    - SD: standard definition (SD)
    - FLUENT: smooth
    - AD: adaptive
    - 2K
    - 4K
  base_info.meta_data.audio_channels
    integer    Number of audio channels.
  base_info.video_url
    string    URL for accessing the original video file.
  base_info.sign_url
    string    Temporary access URL of the original video file stored in OBS. This parameter is valid only for the media file details API.
  base_info.cover_info_array.[N].cover_url
    string    URL for downloading the thumbnail file
  base_info.subtitle_info.[N].url
    string    URL for downloading the subtitle file
  base_info.subtitle_info.[N].id
    integer    Subtitle file ID
  base_info.subtitle_info.[N].type
    string    Subtitle file type
  base_info.subtitle_info.[N].language
    string    Subtitle file language
  base_info.source_path.bucket
    string    OBS bucket name.
  base_info.source_path.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  base_info.source_path.object
    string    File path
  base_info.output_path.bucket
    string    OBS bucket name.
  base_info.output_path.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  base_info.output_path.object
    string    File path
  transcode_info.template_group_name
    string    Transcoding template group name
  transcode_info.output.[N].play_type
    string    Protocol type.
    
    Possible values:
    - hls
    - dash
    - mp4
  transcode_info.output.[N].url
    string    Strreaming URL.
  transcode_info.output.[N].group_id
    string    Transcoding group ID.
  transcode_info.output.[N].group_name
    string    Transcoding group name.
  transcode_info.output.[N].encrypted
    integer    Whether the stream is encrypted
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
  transcode_info.output.[N].quality
    string    Definition
    
    Possible values:
    - FLUENT: smooth
    - SD: standard definition (SD)
    - HD: high definition (HD)
    - FULL_HD: ultra-high-definition (UHD)
  transcode_info.output.[N].meta_data.pack_type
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
  transcode_info.output.[N].meta_data.codec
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
  transcode_info.output.[N].meta_data.audio_codec
    string    Audio encoding format.
    Note: This parameter is available only for media asset metadata and transcoded outputs created after January 01, 2025.
  transcode_info.output.[N].meta_data.duration
    integer    Video duration, in second.
    
    If the original video duration is not an integer, the value of this field is rounded down.
    If the original video duration is less than 1 second, the value of this field is 1.
  transcode_info.output.[N].meta_data.duration_ms
    integer    Video duration, in milliseconds.
  transcode_info.output.[N].meta_data.video_size
    integer    Video file size
    
    Unit: byte
  transcode_info.output.[N].meta_data.width
    integer    Video width, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 3840
    - Possible values for H.265: a multiple of 4 between 320 and 3840
  transcode_info.output.[N].meta_data.hight
    integer    Video height, in pixels. This parameter Deprecated, use height parameter instead.
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  transcode_info.output.[N].meta_data.height
    integer    Video height, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  transcode_info.output.[N].meta_data.bit_rate
    integer    Average video bitrate
  transcode_info.output.[N].meta_data.frame_rate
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
  transcode_info.output.[N].meta_data.quality
    string    Definition
    
    Possible values:
    - FULL_HD: ultra-high-definition (UHD)
    - HD: high definition (HD)
    - SD: standard definition (SD)
    - FLUENT: smooth
    - AD: adaptive
    - 2K
    - 4K
  transcode_info.output.[N].meta_data.audio_channels
    integer    Number of audio channels.
  transcode_info.exec_desc
    string    Execution description
  transcode_info.transcode_status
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
  "asset_id": "41cff636d5b12a51e7eb2838bbf45201",
  "base_info": {
    "category_id": -1,
    "category_name": "Other",
    "cover_info_array": [
      {
        "cover_url": "https://355.cdn-vod.huaweicloud.com/asset/41cff636d5b12a51e7eb2838bbf45201/cover/Cover0.jpg"
      }
    ],
    "create_time": "20190612032250",
    "description": "Avatar, marketed as James Cameron's Avatar, is a 2009 American\nepic science fiction film directed, written, produced, and\nco-edited by James Cameron",
    "last_modified": "20190613075030",
    "meta_data": {
      "audio_codec": "AAC",
      "bit_rate": 173,
      "codec": "H.264",
      "duration": 131,
      "duration_ms": 131000,
      "frame_rate": 30,
      "height": 720,
      "hight": 720,
      "play_type": 0,
      "video_size": 4942645,
      "width": 1280
    },
    "sign_url": "",
    "tags": "test1,test2",
    "title": "Avatar",
    "video_name": "VOD video.mp4",
    "video_type": "MP4",
    "video_url": "https://355.cdn-vod.huaweicloud.com/asset/41cff636d5b12a51e7eb2838bbf45201/5597e59de70722eaeb9b18c274e249b2.mp4"
  },
  "transcode_info": {
    "exec_desc": "Transcode success",
    "output": [
      {
        "encrypted": 0,
        "meta_data": {
          "audio_codec": "AAC",
          "bit_rate": 0,
          "codec": "H.264",
          "duration": 0,
          "duration_ms": 0,
          "frame_rate": 0,
          "height": 0,
          "hight": 0,
          "play_type": 0,
          "video_size": 0,
          "width": 0
        },
        "play_type": "HLS",
        "url": "https://355.cdn-vod.huaweicloud.com/asset/41cff636d5b12a51e7eb2838bbf45201/play_video/index.m3u8"
      },
      {
        "encrypted": 0,
        "meta_data": {
          "audio_codec": "AAC",
          "bit_rate": 421,
          "codec": "H.264",
          "duration": 130,
          "duration_ms": 130000,
          "frame_rate": 30000,
          "height": 480,
          "hight": 480,
          "play_type": 0,
          "quality": "SD",
          "video_size": 7976960,
          "width": 854
        },
        "play_type": "HLS",
        "quality": "SD",
        "url": "https://355.cdn-vod.huaweicloud.com/asset/41cff636d5b12a51e7eb2838bbf45201/play_video/VOD\nVOD video_1_854X480_600_0.m3u8"
      },
      {
        "encrypted": 0,
        "meta_data": {
          "audio_codec": "AAC",
          "bit_rate": 0,
          "codec": "H.264",
          "duration": 0,
          "duration_ms": 0,
          "frame_rate": 0,
          "height": 0,
          "hight": 0,
          "play_type": 0,
          "video_size": 0,
          "width": 0
        },
        "play_type": "DASH",
        "url": "https://355.cdn-vod.huaweicloud.com/asset/41cff636d5b12a51e7eb2838bbf45201/play_video/index.mpd"
      },
      {
        "encrypted": 0,
        "meta_data": {
          "audio_codec": "AAC",
          "bit_rate": 421,
          "codec": "H.264",
          "duration": 130,
          "duration_ms": 130000,
          "frame_rate": 30000,
          "height": 480,
          "hight": 480,
          "play_type": 0,
          "quality": "SD",
          "video_size": 7976960,
          "width": 854
        },
        "play_type": "DASH",
        "quality": "SD"
      }
    ],
    "template_group_name": "system_template_group",
    "transcode_status": "TRANSCODE_SUCCEED"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10064",
  "error_msg": "Media asset classification does not exist, please check."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
