# PublishAssetFromObs

If you have stored audio/video files in an OBS bucket before using VOD, you can call this API to dump the files to VOD so that VOD can manage your files. Before calling this API, you need to call the API for [Authorizing Access to OBS](https://support.huaweicloud.com/en-us/api-vod/vod_04_0199.html) to authorize VOD to access the OBS bucket where the audio/video files are stored.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/reproduction`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --input.bucket
    required    string    body    OBS bucket name.
  --input.location
    required    string    body    Name of the region where the bucket is located. For example, the region name of CN North-Beijing4 is cn-north-4. The created bucket must be in the region of the VOD service.
  --input.object
    required    string    body    File path
  --title
    required    string    body    Media file title. The value is UTF-8-encoded and contains a maximum of 128 characters.
  --video_type
    required    string    body    Dumped audio/video file format
    
    Possible values:
    - Video files: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, MKV, and HLS
    - Audio files: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
    
    If an audio file is uploaded, transcoding, watermarking, and subtitling are not supported.
    
    > When **video_type** is set to HLS, **storage_mode** must be set to storage in a tenant bucket, and the output path and input path must be in the same directory.
  --auto_encrypt
    optional    integer    body    Whether to automatically encrypt a file
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0
    
    If encryption is required, a transcoding template must be configured and the transcoded file must be in HLS format.
  --auto_preheat
    optional    integer    body    Whether to automatically pre-load content to the CDN
    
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
  --description
    optional    string    body    Video description. The value contains a maximum of 1024 characters.
  --output_bucket
    optional    string    body    Output bucket name. This parameter is mandatory when **storage_mode** is set to 1.
  --output_path
    optional    string    body    Output path name. This parameter is mandatory when **storage_mode** is set to 1.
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
  --storage_mode
    optional    integer    body    Storage mode
    
    Possible values:
    - 0: Videos are copied to a VOD bucket.
    - 1: Videos are stored in a tenant bucket.
    
    Default value: 0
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
  --workflow_name
    optional    string    body    Workflow name
    
    If this parameter is specified, the specified workflow is used to process the uploaded audio/video. You can configure a workflow on the VOD console. For details, see [Workflow Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod010041.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD PublishAssetFromObs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD PublishAssetFromObs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_encrypt": 0,
    "auto_preheat": 0,
    "auto_publish": 0,
    "category_id": 0,
    "description": "string",
    "input": {
      "bucket": "string",
      "location": "string",
      "object": "string"
    },
    "output_bucket": "string",
    "output_path": "string",
    "review": {
      "interval": 0,
      "politics": 0,
      "porn": 0,
      "template_id": "string",
      "terrorism": 0
    },
    "storage_mode": 0,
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
    "video_type": "MP4",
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
hcloud VOD PublishAssetFromObs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media file ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65"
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
