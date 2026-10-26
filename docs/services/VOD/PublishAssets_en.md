# PublishAssets

Sets the status of the media file to published. Media files can be published in batches.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/status/publish`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id.[N]
    required    array<string>    body    Media file ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD PublishAssets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD PublishAssets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD PublishAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_info_array.[N].asset_id
    string    Media file ID.
  asset_info_array.[N].status
    string    Media file status
    
    Possible values:
    - UNCREATED: The media ID does not exist.
    - DELETED: The file has been deleted.
    - CANCELLED: The upload has been canceled.
    - SERVER_ERROR: File upload failed due to a VOD server fault.
      - UPLOAD_FAILED: File upload to OBS failed.
    - CREATING: The file is being created.
    - PUBLISHED: The media file has been published.
    - WAITING_TRANSCODE: The media file is to be published (to be transcoded).
      - TRANSCODING: The media file is to be published (being transcoded).
      - TRANSCODE_FAILED: The media file is to be published (transcoding failed).
      - TRANSCODE_SUCCEED: The media file is to be published (transcoding succeeded).
    - CREATED: The media file is to be published (not transcoded).
    - NO_ASSET: The media file does not exist.
    - DELETING: The file is being deleted.
    - DELETE_FAILED: File deletion failed.
    - OBS_CREATING: The task for dumping data to OBS is being created.
    - OBS_CREATE_FAILED: Data dump to OBS failed.
    - OBS_CREATE_SUCCESS: Data has been dumped to OBS.
  asset_info_array.[N].description
    string    Media file substatus or description
    - Describes the exception cause of an abnormal media file.
    - Describes the processing information of a normal media file.
  asset_info_array.[N].is_multi_transcode
    boolean    Whether there are multiple transcoding modes.
  asset_info_array.[N].base_info.title
    string    Media file title.
    
    The value is UTF-8-encoded and contains a maximum of 128 characters.
  asset_info_array.[N].base_info.video_name
    string    Media file name
  asset_info_array.[N].base_info.description
    string    Media file description.
    
    The value contains a maximum of 1024 characters.
  asset_info_array.[N].base_info.category_id
    integer    Media file category ID.
  asset_info_array.[N].base_info.category_name
    string    Media file category name.
  asset_info_array.[N].base_info.create_time
    string    Time when the media file was created.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  asset_info_array.[N].base_info.last_modified
    string    Time when the media file was last modified.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  asset_info_array.[N].base_info.video_type
    string    Audio/Video file type
    
    Possible values:
    - Video files: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, and MKV
    - Audio files: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
  asset_info_array.[N].base_info.tags
    string    Media file label.
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  asset_info_array.[N].base_info.meta_data.pack_type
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
  asset_info_array.[N].base_info.meta_data.codec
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
  asset_info_array.[N].base_info.meta_data.audio_codec
    string    Audio encoding format.
    Note: This parameter is available only for media asset metadata and transcoded outputs created after January 01, 2025.
  asset_info_array.[N].base_info.meta_data.duration
    integer    Video duration, in second.
    
    If the original video duration is not an integer, the value of this field is rounded down.
    If the original video duration is less than 1 second, the value of this field is 1.
  asset_info_array.[N].base_info.meta_data.duration_ms
    integer    Video duration, in milliseconds.
  asset_info_array.[N].base_info.meta_data.video_size
    integer    Video file size
    
    Unit: byte
  asset_info_array.[N].base_info.meta_data.width
    integer    Video width, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 3840
    - Possible values for H.265: a multiple of 4 between 320 and 3840
  asset_info_array.[N].base_info.meta_data.hight
    integer    Video height, in pixels. This parameter Deprecated, use height parameter instead.
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  asset_info_array.[N].base_info.meta_data.height
    integer    Video height, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  asset_info_array.[N].base_info.meta_data.bit_rate
    integer    Average video bitrate
  asset_info_array.[N].base_info.meta_data.frame_rate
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
  asset_info_array.[N].base_info.meta_data.quality
    string    Definition
    
    Possible values:
    - FULL_HD: ultra-high-definition (UHD)
    - HD: high definition (HD)
    - SD: standard definition (SD)
    - FLUENT: smooth
    - AD: adaptive
    - 2K
    - 4K
  asset_info_array.[N].base_info.meta_data.audio_channels
    integer    Number of audio channels.
  asset_info_array.[N].base_info.video_url
    string    URL for accessing the original video file.
  asset_info_array.[N].base_info.sign_url
    string    Temporary access URL of the original video file stored in OBS. This parameter is valid only for the media file details API.
  asset_info_array.[N].base_info.cover_info_array.[N].cover_url
    string    URL for downloading the thumbnail file
  asset_info_array.[N].base_info.subtitle_info.[N].url
    string    URL for downloading the subtitle file
  asset_info_array.[N].base_info.subtitle_info.[N].id
    integer    Subtitle file ID
  asset_info_array.[N].base_info.subtitle_info.[N].type
    string    Subtitle file type
  asset_info_array.[N].base_info.subtitle_info.[N].language
    string    Subtitle file language
  asset_info_array.[N].base_info.source_path.bucket
    string    OBS bucket name.
  asset_info_array.[N].base_info.source_path.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  asset_info_array.[N].base_info.source_path.object
    string    File path
  asset_info_array.[N].base_info.output_path.bucket
    string    OBS bucket name.
  asset_info_array.[N].base_info.output_path.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  asset_info_array.[N].base_info.output_path.object
    string    File path
  asset_info_array.[N].play_info_array.[N].play_type
    string    Playback protocol type.
    
    Possible values:
    - hls
    - dash
    - mp4
  asset_info_array.[N].play_info_array.[N].group_id
    string    Transcoding group ID.
  asset_info_array.[N].play_info_array.[N].group_name
    string    Transcoding group name.
  asset_info_array.[N].play_info_array.[N].url
    string    Strreaming URL.
  asset_info_array.[N].play_info_array.[N].encrypted
    integer    Whether the stream is encrypted
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0
  asset_info_array.[N].play_info_array.[N].meta_data.pack_type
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
  asset_info_array.[N].play_info_array.[N].meta_data.codec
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
  asset_info_array.[N].play_info_array.[N].meta_data.audio_codec
    string    Audio encoding format.
    Note: This parameter is available only for media asset metadata and transcoded outputs created after January 01, 2025.
  asset_info_array.[N].play_info_array.[N].meta_data.duration
    integer    Video duration, in second.
    
    If the original video duration is not an integer, the value of this field is rounded down.
    If the original video duration is less than 1 second, the value of this field is 1.
  asset_info_array.[N].play_info_array.[N].meta_data.duration_ms
    integer    Video duration, in milliseconds.
  asset_info_array.[N].play_info_array.[N].meta_data.video_size
    integer    Video file size
    
    Unit: byte
  asset_info_array.[N].play_info_array.[N].meta_data.width
    integer    Video width, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 3840
    - Possible values for H.265: a multiple of 4 between 320 and 3840
  asset_info_array.[N].play_info_array.[N].meta_data.hight
    integer    Video height, in pixels. This parameter Deprecated, use height parameter instead.
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  asset_info_array.[N].play_info_array.[N].meta_data.height
    integer    Video height, in pixels
    - Possible values for H.264: a multiple of 2 between 32 and 2160
    - Possible values for H.265: a multiple of 4 between 240 and 2160
  asset_info_array.[N].play_info_array.[N].meta_data.bit_rate
    integer    Average video bitrate
  asset_info_array.[N].play_info_array.[N].meta_data.frame_rate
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
  asset_info_array.[N].play_info_array.[N].meta_data.quality
    string    Definition
    
    Possible values:
    - FULL_HD: ultra-high-definition (UHD)
    - HD: high definition (HD)
    - SD: standard definition (SD)
    - FLUENT: smooth
    - AD: adaptive
    - 2K
    - 4K
  asset_info_array.[N].play_info_array.[N].meta_data.audio_channels
    integer    Number of audio channels.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_info_array": [
    {
      "asset_id": "f488337c31c8e4622f1590735b134c65",
      "base_info": {
        "category_id": -1,
        "category_name": "Other",
        "create_time": "20180209024019",
        "description": "Avatar, test",
        "last_modified": "20180209024019",
        "tags": "mytags",
        "title": "Avatar test test",
        "video_name": "Avatar_480P.mp4",
        "video_type": "MP4"
      },
      "description": "Asset meta download fail, errorCode is VOD.100021010,\nerrorMag is Internal server communication is abnormal",
      "status": "UNCREATED"
    },
    {
      "asset_id": "07ba4d46463355e800c2f42f628f0631",
      "description": "no asset",
      "status": " UNCREATED"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
