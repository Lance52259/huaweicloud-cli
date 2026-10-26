# UpdateAsset

After a media file is created, upload a thumbnail, update a video file, or update the existing thumbnail.

After a video file is updated, call the API for [Confirming Media Upload](https://support.huaweicloud.com/en-us/api-vod/vod_04_0198.html) to notify VOD.

You do not need to call the API after updating or uploading a thumbnail.

You can upload an updated video by part. For details, see [Example 2: Uploading a Media File More Than 20 MB by Part](https://support.huaweicloud.com/en-us/api-vod/vod_04_0216.html).

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/asset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    required    string    body    Media file ID.
  --cover_id
    optional    integer    body    Thumbnail ID
    
    Value range: [0,7]
    
    Currently, only one thumbnail is supported. Therefore, this parameter must be set to 0.
  --cover_md5
    optional    string    body    MD5 value of the thumbnail file
  --cover_type
    optional    string    body    Thumbnail image format
    
    Possible values:
    - JPG
    - PNG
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
  --video_md5
    optional    string    body    MD5 value of a video file
    
    You are advised to generate the MD5 value by referring to [Generating an MD5 Value](https://support.huaweicloud.com/en-us/api-vod/vod_04_0212.html).
  --video_name
    optional    string    body    Video file name
    
    The file name extension is optional.
  --video_type
    optional    string    body    Video file type
    The value can be MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, MPEG, 3GP, ASF, or MKV.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD UpdateAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id": "value",
    "cover_id": 1,
    "cover_md5": "value",
    "cover_type": "value",
    "subtitles": [
      {
        "description": "value",
        "id": 1,
        "language": "value",
        "md5": "value",
        "name": "value",
        "type": "value"
      }
    ],
    "video_md5": "value",
    "video_name": "value",
    "video_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD UpdateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media file ID.
  video_upload_url
    string    URL for uploading videos.
    
    Uploads a video file (≤ 20 MB) from the client. The URL contains temporary authorization information. If the file size is greater than 20 MB, the file needs to be uploaded by part.
    
    >
    You can use PUT requests to upload video files to **video_upload_url**. Configure **Content-Type** according to the type of the video file to be uploaded. The value is in the format of video/*video format*, for example, video/mp4.
  cover_upload_url
    string    URL for uploading thumbnail files.
    
    >
    You can use PUT requests to upload thumbnail images to **cover_upload_url**. Configure **Content-Type** according to the type of the thumbnail file to be uploaded. The value is in the format of image/*image format*, for example, image/png.
  subtitle_upload_urls.[N]
    array<string>    URL for uploading subtitles.
    
    >
    You can use PUT requests to upload subtitle files to **subtitle_upload_urls**. Configure **Content-Type** according to the type of the subtitle file to be uploaded. For example, the value can be application/octet-stream.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65",
  "cover_upload_url": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/cover/Cover0.jpg?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518148410\u0026Signature=DVwzU6ejlKlSdAbwFXaSy67JpuA%3D",
  "subtitle_upload_urls": [
    "https://obs-vod-1.obs.cn-north-4.myhuaweicloud.com:443/14ce1d4437164aba8b364ce15866154e/53a018d2dc53ca07eb5a07a839205c9d/subtitle/1.srt?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026amp;Expires=1534760131\u0026amp;Signature=twZPabMSf%2FO%2B2H3mpo3Gsqk1uIo%3D"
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
