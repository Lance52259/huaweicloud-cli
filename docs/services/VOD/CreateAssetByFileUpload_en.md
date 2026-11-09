# CreateAssetByFileUpload

When calling this API to create a media file, you need to upload the corresponding media file to the OBS bucket of VOD.


 If the media file to be uploaded is smaller than 20 MB, use the PUT method to upload the file to the URL returned by the API. For details, see [Example 1: Uploading a Media File Less Than 20 MB](https://support.huaweicloud.com/en-us/api-vod/vod_04_0195.html).


If the media file to be uploaded is larger than 20 MB, it must be split into binary streams before being uploaded. For details about how to use this API, see [Example 2: Uploading a Media File More Than 20 MB by Part](https://support.huaweicloud.com/en-us/api-vod/vod_04_0216.html).

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --title
    required    string    body    Media file title. The value is UTF-8-encoded and contains a maximum of 128 characters.
  --video_name
    required    string    body    Audio/Video file name. The value contains a maximum of 128 characters.
    
    The file name extension is optional.
  --video_type
    required    string    body    Format of an uploaded audio/video file
    
    Possible values:
    - Video files: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, MKV, and HLS
    - Audio files: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
    
    If an audio file is uploaded, transcoding, watermarking, and subtitling are not supported.
  --auto_encrypt
    optional    integer    body    Whether to automatically encrypt a file
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0
    
    A file must be encrypted and transcoded at the same time. When encryption is required, the transcoding parameter cannot be empty and the output file must be in HLS format.
  --auto_preheat
    optional    string    body    Whether to automatically pre-load content to the CDN
    
    Possible values:
    - 0: The content is not automatically pre-loaded.
    - 1: The content is automatically pre-loaded.
    
    Default value: 0
  --auto_publish
    optional    integer    body    Whether to publish the content automatically
    
    Possible values:
    - 0: The content is not automatically published.
    - 1: The content is automatically published.
    
    Default value: 1
  --category_id
    optional    integer    body    Media file category ID
    
    You can call the API for [Creating a Media Category](https://support.huaweicloud.com/en-us/api-vod/vod_04_0028.html) or choose [Category Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod010006.html) on the VOD console to create a media asset category and obtain the category ID.
    
    > If this parameter is not specified or is set to **-1**, the uploaded audio/video files fall into the preconfigured **Other** category.
  --cover_md5
    optional    string    body    MD5 value of the thumbnail file
  --cover_type
    optional    string    body    Thumbnail image format
    
    Possible values:
    - JPG
    - PNG
    
    The name of the uploaded thumbnail is fixed, and the extension is the abbreviation of the thumbnail file format, for example, cover0.jpg and cover1.png.
    If the file format is not specified, the thumbnail file does not have a file name extension.
    
    If the image format is specified, the first-frame snapshot will not be used as the thumbnail. You need to upload a thumbnail.
  --description
    optional    string    body    Video description. The value contains a maximum of 1024 characters.
  --review.interval
    optional    integer    body    Snapshots are captured by interval, Value range: [1,100], only exist in respone parameter.
  --review.politics
    optional    integer    body    The label indicates the information about a political figure, Value range: [1,100], only exist in respone parameter.
  --review.porn
    optional    integer    body    The label indicates the pornographic information, Value range: [1,100], only exist in respone parameter.
  --review.template_id
    optional    string    body    Review template ID. You can obtain the review template after configuring it on the VOD console. For details, see [Review Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0057.html).
  --review.terrorism
    optional    integer    body    The label indicates the terrorism-related information, such as guns, knives, and fire, Value range: [1,100], only exist in respone parameter.
  --subtitles.[N].description
    optional    string    body    Subtitle description
  --subtitles.[N].id
    optional    integer    body    Subtitle ID
    
    Value range: [1,8]
  --subtitles.[N].language
    optional    string    body    Subtitle language
    
    Possible values:
    - CN: Chinese subtitle
    - EN: English subtitle
  --subtitles.[N].md5
    optional    string    body    MD5 value of the subtitle file
  --subtitles.[N].name
    optional    string    body    subtitle name
  --subtitles.[N].type
    optional    string    body    Subtitle file format. Currently, only SRT is supported.
  --tags
    optional    string    body    Video label.
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  --template_group_name
    optional    string    body    Transcoding template group name
    
    If this parameter is specified, the specified transcoding template is used to transcode the uploaded audio/video. You can configure a transcoding template on the VOD console. For details, see [Transcoding Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0072.html).
    
    >
    If both **template_group_name** and **workflow_name** are specified, **template_group_name** takes effect.
  --thumbnail.aspect_ratio
    optional    integer    body    Aspect ratio
    
    Possible values:
    - 0: adaptive (the original aspect ratio is retained)
    - 1: 16:9
    
    Default value: 0
  --thumbnail.cover_position
    optional    integer    body    The value indicates which snapshot is specified as the thumbnail.
    
    Default value: 1
  --thumbnail.dots.[N]
    optional    array<integer>    body    This parameter is mandatory when **type** is set to dots. Array of time points when a snapshot is taken. '
  --thumbnail.format
    optional    integer    body    Snapshot file format
    
    Possible values:
    - 1: jpg
    
    Default value: 1
  --thumbnail.max_length
    optional    integer    body    The longest side of a snapshot.
    
    Unit: pixel
    
    The width of the snapshot is scaled proportionally with the longest side and input video pixel.
  --thumbnail.quantity
    optional    integer    body    This parameter is mandatory when **type** is set to **quantity**. Snapshots are captured based on the specified quantity and video duration.
    
    Value range: an integer between 1 and 10
  --thumbnail.quantity_time
    optional    integer    body    This parameter is optional when **type** is set to **quantity**. Snapshots are captured based on the specified quantity at a specified interval.
    
    Value range: an integer between 0 and 2,147,483,647
  --thumbnail.time
    optional    integer    body    This parameter is mandatory when **type** is set to time. Interval for sampling
    
    Value range: an integer between 1 and 12
    
    Unit: second
  --thumbnail.type
    optional    string    body    Snapshot capturing mode
    
    Possible values:
    - time: Snapshots are captured by interval.
    - dots: Snapshots are captured at a specified time point.
    - quantity: Snapshots are captured based on the specified quantity and video duration.
  --video_md5
    optional    string    body    MD5 value of a video file
    
    You are advised to generate the MD5 value by referring to [Generating an MD5 Value](https://support.huaweicloud.com/en-us/api-vod/vod_04_0212.html).
  --workflow_name
    optional    string    body    Workflow name
    
    If this parameter is specified, the specified workflow is used to process the uploaded audio/video. You can configure a workflow on the VOD console. For details, see [Workflow Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod010041.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateAssetByFileUpload --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateAssetByFileUpload --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_encrypt": 0,
    "auto_preheat": "integer",
    "auto_publish": "integer",
    "category_id": "integer",
    "cover_md5": "string",
    "cover_type": "JPG",
    "description": "string",
    "review": {
      "interval": 0,
      "politics": 0,
      "porn": 0,
      "template_id": "string",
      "terrorism": 0
    },
    "subtitles": [
      {
        "description": "string",
        "id": 0,
        "language": "CN",
        "md5": "string",
        "name": "string",
        "type": "SRT"
      }
    ],
    "tags": "string",
    "template_group_name": "string",
    "thumbnail": {
      "aspect_ratio": 0,
      "cover_position": 0,
      "dots": [
        {}
      ],
      "format": 0,
      "max_length": 0,
      "quantity": 0,
      "quantity_time": 0,
      "time": 0,
      "type": "time"
    },
    "title": "string",
    "video_md5": "string",
    "video_name": "string",
    "video_type": "string",
    "workflow_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD CreateAssetByFileUpload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media ID
  video_upload_url
    string    URL for uploading videos
  cover_upload_url
    string    URL for uploading thumbnails
  subtitle_upload_urls.[N]
    array<string>    Array in the URL for uploading subtitles
  target.bucket
    string    OBS bucket name.
  target.location
    string    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  target.object
    string    File path
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65",
  "cover_upload_url": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/cover/Cover0.jpg?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518147619\u0026Signature=eVoLA54Qi6cG9vZbS3fuaIw1RDQ%3D",
  "subtitle_upload_urls": [
    "https://obs-vod-1.obs.cn-north-4.myhuaweicloud.com:443/14ce1d4437164aba8b364ce15866154e/53a018d2dc53ca07eb5a07a839205c9d/subtitle/1.srt?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1534760131\u0026Signature=twZPabMSf%2FO%2B2H3mpo3Gsqk1uIo%3D"
  ],
  "target": {
    "bucket": "obs-vod-1",
    "location": "cn-north-4",
    "object": "093bb6b6c4fc460ab90a40d8b821dda3/a2053aef99725711dad3e02dc6cd5f89/0a9b70035b78b8a19c6d9e7c2693d93c.mp4"
  },
  "video_upload_url": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/Avatar_480P.mp4?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518147618\u0026Signature=kZYh0hEos2VJhjjdHC2zVAHGyXA%3D"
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
