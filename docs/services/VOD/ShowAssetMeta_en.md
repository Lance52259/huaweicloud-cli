# ShowAssetMeta

Queries media files by ID, category, status, start time and end time

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --assetStatus
    optional    array<string>    query    Media file status
    
    Possible values:
    - PUBLISHED: The file has been published.
    - CREATED: The file has not been published.
  --asset_id
    optional    array<string>    query    Media file ID. A maximum of 10 media files can be queried at a time.
  --category_id
    optional    integer    query    Category ID
  --end_time
    optional    string    query    End time. This parameter is invalid when **asset_id** is specified.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --page
    optional    integer    query    Page number. This parameter is invalid when **asset_id** is specified.
    
    Default value: 0
  --query_string
    optional    string    query    String for fuzzy search in the media file title and description
  --size
    optional    integer    query    Number of records on each page. This parameter is invalid when **asset_id** is specified.
    
    Value range: [1,100]
    
    Default value: 10
  --start_time
    optional    string    query    Start time. This parameter is invalid when **asset_id** is specified.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --status
    optional    array<string>    query    Media file status
    
    Possible values:
    - UNCREATED: The media ID does not exist.
    - DELETED: The media file has been deleted.
    - CANCELLED: The upload has been canceled.
    - SERVER_ERROR: File upload failed due to a VOD server fault.
    - UPLOAD_FAILED: File upload to OBS failed.
    - CREATING: The media file is being created.
    - PUBLISHED: The file has been published.
    - TRANSCODING: The media file is to be published (being transcoded).
    - TRANSCODE_FAILED: The media file is to be published (transcoding failed).
    - TRANSCODE_SUCCEED: The media file is to be published (transcoding succeeded).
    - CREATED: The media file is to be published (not transcoded).
  --tags
    optional    string    query    Media file label
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  --transcodeStatus
    optional    array<string>    query    Transcoding status
    
    Possible values:
    - TRANSCODING: The file is being transcoded.
    - TRANSCODE_FAILED: Transcoding failed.
    - TRANSCODE_SUCCEED: Transcoding succeeded.
    - UN_TRANSCODE: The file has not been transcoded.
    - WAITING_TRANSCODE: The file is to be transcoded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ShowAssetMeta --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ShowAssetMeta --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "assetStatus": [
      "value1"
    ],
    "asset_id": [
      "value1"
    ],
    "category_id": 1,
    "end_time": "value",
    "page": 1,
    "query_string": "value",
    "size": 1,
    "start_time": "value",
    "status": [
      "value1"
    ],
    "tags": "value",
    "transcodeStatus": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ShowAssetMeta --cli-profile=profileName --cli-jsonInput=request.json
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
  is_truncated
    integer    Whether the query results are truncated
    
    Possible values:
    - 1: Not all query results are returned.
    - 0: All query results are returned.
  total
    integer    Queries the total number of media files
    
    >
    Currently, statistics about up to 20,000 media files can be collected. To query the total number of media files, submit a service ticket. For details, see [Submitting a Service Ticket](https://console.huaweicloud.com/ticket/?#/ticketindex/business?productTypeId=462902cc39a04ab3a429df872021f970).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_info_array": [
    {
      "asset_id": "652c1e4085afeb22fdc256c6757d751b",
      "base_info": {
        "category_id": -1,
        "category_name": "Other",
        "cover_info_array": [
          {
            "cover_url": "https://651.cdn-vod.huaweicloud.com/asset/652c1e4085afeb22fdc256c6757d751b/cover/Cover0.jpg"
          }
        ],
        "create_time": "20190704144303",
        "description": null,
        "last_modified": "20190704144303",
        "meta_data": {
          "audio_codec": "AAC",
          "bit_rate": 448,
          "codec": "H.264",
          "duration": 244,
          "duration_ms": 244000,
          "frame_rate": 30,
          "height": 288,
          "hight": 288,
          "pack_type": null,
          "play_type": 0,
          "quality": null,
          "video_size": 13682041,
          "width": 512
        },
        "output_path": {
          "bucket": "obs-host",
          "location": "cn-north-4",
          "object": "output/652c1e4085afeb22fdc256c6757d751b/"
        },
        "sign_url": "",
        "source_path": {
          "bucket": "obs-host",
          "location": "cn-north-4",
          "object": "1/okFLV.flv"
        },
        "subtitle_info": [],
        "tags": null,
        "title": "okFLV.flv",
        "video_name": "okFLV.flv",
        "video_type": "FLV",
        "video_url": "https://651.cdn-vod.huaweicloud.com/asset/652c1e4085afeb22fdc256c6757d751b/45c2493abe68de3dac7e98b0dadcf8ce.flv"
      },
      "description": "Asset meta is published",
      "play_info_array": [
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
            "pack_type": null,
            "play_type": 0,
            "quality": null,
            "video_size": 0,
            "width": 0
          },
          "play_type": "hls",
          "url": "https://651.cdn-vod.huaweicloud.com/asset/652c1e4085afeb22fdc256c6757d751b/play_video/index.m3u8"
        },
        {
          "encrypted": 0,
          "meta_data": {
            "audio_codec": "AAC",
            "bit_rate": 534,
            "codec": "H.264",
            "duration": 205,
            "duration_ms": 205000,
            "frame_rate": 0,
            "height": 288,
            "hight": 288,
            "pack_type": null,
            "play_type": 0,
            "quality": null,
            "video_size": 14669824,
            "width": 512
          },
          "play_type": "hls",
          "url": "https://651.cdn-vod.huaweicloud.com/asset/652c1e4085afeb22fdc256c6757d751b/play_video/b5d498082bbcff7a2055041d803ae2f9_1.m3u8"
        }
      ],
      "status": "PUBLISHED"
    }
  ],
  "is_truncated": 0,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
