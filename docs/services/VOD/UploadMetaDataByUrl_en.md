# UploadMetaDataByUrl

Pulls an audio/video file offline from its URL and uploads it to VOD

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/upload_by_url`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --upload_metadatas.[N].title
    required    string    body    Media file title. The value is UTF-8-encoded and contains a maximum of 128 characters.
  --upload_metadatas.[N].url
    required    string    body    URL of the source audio/video file
    
    
    > The URL must end with a file name extension. Currently, only HTTP and HTTPS are supported.
  --upload_metadatas.[N].video_type
    required    string    body    Format of an uploaded audio/video file
    
    Possible values:
    - Video files: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, MKV, and M3U8
    - Audio files: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
    
    If an audio file is uploaded, transcoding, watermarking, and subtitling are not supported.
  --upload_metadatas.[N].auto_encrypt
    optional    integer    body    Whether to automatically encrypt a file
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0 If encryption is required, a transcoding template must be configured and the transcoded file must be in HLS format.
  --upload_metadatas.[N].auto_preheat
    optional    integer    body    Whether to automatically pre-load content to the CDN
    
    Possible values:
    - 0: The content is not automatically pre-loaded.
    - 1: The content is automatically pre-loaded.
    
    Default value: 0
  --upload_metadatas.[N].auto_publish
    optional    integer    body    Whether to publish the content automatically
    
    Possible values:
    - 0: The content is not automatically published.
    - 1: The content is automatically published.
    
    Default value: 1
  --upload_metadatas.[N].category_id
    optional    integer    body    Media file category ID
    
    You can call the API for [Creating a Media Category](https://support.huaweicloud.com/en-us/api-vod/vod_04_0028.html) or choose [Category Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod010006.html) on the VOD console to create a media asset category and obtain the category ID.
    
    > If this parameter is not specified or is set to **-1**, the uploaded audio/video files fall into the preconfigured **Other** category.
  --upload_metadatas.[N].description
    optional    string    body    Video description. The value contains a maximum of 1024 characters.
  --upload_metadatas.[N].review.interval
    optional    integer    body    Snapshots are captured by interval, Value range: [1,100], only exist in respone parameter.
  --upload_metadatas.[N].review.politics
    optional    integer    body    The label indicates the information about a political figure, Value range: [1,100], only exist in respone parameter.
  --upload_metadatas.[N].review.porn
    optional    integer    body    The label indicates the pornographic information, Value range: [1,100], only exist in respone parameter.
  --upload_metadatas.[N].review.template_id
    optional    string    body    Review template ID. You can obtain the review template after configuring it on the VOD console. For details, see [Review Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0057.html).
  --upload_metadatas.[N].review.terrorism
    optional    integer    body    The label indicates the terrorism-related information, such as guns, knives, and fire, Value range: [1,100], only exist in respone parameter.
  --upload_metadatas.[N].tags
    optional    string    body    Video label.
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  --upload_metadatas.[N].template_group_name
    optional    string    body    Transcoding template group name
    
    If this parameter is specified, the specified transcoding template is used to transcode the uploaded audio/video. You can configure a transcoding template on the VOD console. For details, see [Transcoding Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0072.html).
    
    > If both **template_group_name** and **workflow_name** are specified, **template_group_name** takes effect.
  --upload_metadatas.[N].thumbnail.aspect_ratio
    optional    integer    body    Aspect ratio
    
    Possible values:
    - 0: adaptive (the original aspect ratio is retained)
    - 1: 16:9
    
    Default value: 0
  --upload_metadatas.[N].thumbnail.cover_position
    optional    integer    body    The value indicates which snapshot is specified as the thumbnail.
    
    Default value: 1
  --upload_metadatas.[N].thumbnail.dots.[N]
    optional    array<integer>    body    This parameter is mandatory when **type** is set to dots. Array of time points when a snapshot is taken. '
  --upload_metadatas.[N].thumbnail.format
    optional    integer    body    Snapshot file format
    
    Possible values:
    - 1: jpg
    
    Default value: 1
  --upload_metadatas.[N].thumbnail.max_length
    optional    integer    body    The longest side of a snapshot.
    
    Unit: pixel
    
    The width of the snapshot is scaled proportionally with the longest side and input video pixel.
  --upload_metadatas.[N].thumbnail.quantity
    optional    integer    body    This parameter is mandatory when **type** is set to **quantity**. Snapshots are captured based on the specified quantity and video duration.
    
    Value range: an integer between 1 and 10
  --upload_metadatas.[N].thumbnail.quantity_time
    optional    integer    body    This parameter is optional when **type** is set to **quantity**. Snapshots are captured based on the specified quantity at a specified interval.
    
    Value range: an integer between 0 and 2,147,483,647
  --upload_metadatas.[N].thumbnail.time
    optional    integer    body    This parameter is mandatory when **type** is set to time. Interval for sampling
    
    Value range: an integer between 1 and 12
    
    Unit: second
  --upload_metadatas.[N].thumbnail.type
    optional    string    body    Snapshot capturing mode
    
    Possible values:
    - time: Snapshots are captured by interval.
    - dots: Snapshots are captured at a specified time point.
    - quantity: Snapshots are captured based on the specified quantity and video duration.
  --upload_metadatas.[N].workflow_name
    optional    string    body    Workflow name
    
    If this parameter is specified, the specified workflow is used to process the uploaded audio/video. You can configure a workflow on the VOD console. For details, see [Workflow Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod010041.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD UploadMetaDataByUrl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UploadMetaDataByUrl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "upload_metadatas": [
      {
        "auto_encrypt": 0,
        "auto_preheat": 0,
        "auto_publish": 0,
        "category_id": 0,
        "description": "string",
        "review": {
          "interval": 0,
          "politics": 0,
          "porn": 0,
          "template_id": "string",
          "terrorism": 0
        },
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
        "url": "string",
        "video_type": "MP4",
        "workflow_name": "string"
      }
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
hcloud VOD UploadMetaDataByUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  upload_assets.[N].url
    string    Media file URL
  upload_assets.[N].asset_id
    string    ID of the new media file
  upload_assets.[N].error_code
    string    Error code.
  upload_assets.[N].error_msg
    string    Error description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "upload_assets": [
    {
      "asset_id": "f488337c31c8e4622f1590735b134c65",
      "error_code": null,
      "error_msg": null,
      "url": "https://mpc-test.obs.cn-north-4.myhuaweicloud.com/Avatar_480P.mp4"
    },
    {
      "asset_id": "f488337c31c8e4622f1590525b134c65",
      "error_code": null,
      "error_msg": null,
      "url": "https://mpc-test.obs.cn-north-4.myhuaweicloud.com/Avatar_720.mp4"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10003",
  "error_msg": "The specified key does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
