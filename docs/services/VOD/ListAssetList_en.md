# ListAssetList

Queries media files. Each record in the list contains the brief information of a media file.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/list`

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
    optional    array<string>    query    Media file ID. A maximum of 10 media files can be queried at a time.
  --category_id
    optional    integer    query    Category ID
  --end_time
    optional    string    query    End time.
    
    The format is yyyymmddhhm mss. The value must be a UTC time irrelevant to the time zone.
  --media_type
    optional    array<string>    query    Format of the audio/video file. Files of up to 20 different formats can be queried.
    
    Possible values:
    - Video file formats: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, and MPEG
    - Audio file formats: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
  --order
    optional    string    query    Specifies the query sequence, that is, by **createTime** or in reverse order.
  --page
    optional    integer    query    Page number.
    
    Default value: 0
  --query_string
    optional    string    query    String for fuzzy search in the media file title, description, and category
  --size
    optional    integer    query    Number of records on each page.
    
    Value range: [1,100]
    
    Default value: 10
  --start_time
    optional    string    query    Start time.
    
    The format is yyyymmddhhm mss. The value must be a UTC time irrelevant to the time zone.
  --status
    optional    array<string>    query    Media file status. The statuses of multiple media files can be queried at the same time.
    
    Possible values:
    - CREATING: The file is being uploaded.
    - FAILED: Upload failed.
    - CREATED: The file has been uploaded.
    - PUBLISHED: The file has been published.
    - TRANSCODING: The file is being transcoded.
    - TRANSCODE_SUCCEED: Transcoding succeeded.
    - TRANSCODE_FAILED: Transcoding failed.
    - THUMBNAILING: Snapshots are being captured.
    - THUMBNAIL_SUCCEED: Snapshot capturing succeeded.
    - THUMBNAIL_FAILED: Snapshot capturing failed.
    - UN_REVIEW: The file has not been reviewed.
    - REVIEWING: The file is being reviewed.
    - REVIEW_SUSPICIOUS: The file failed the review and is to be manually reviewed.
    - REVIEW_PASSED: The file is approved.
    - REVIEW_FAILED: The file failed the review.
    - REVIEW_BLOCKED: The file has been blocked.
  --tags
    optional    string    query    Media file label Each label contains up to 16 characters and up to 16 labels are allowed. Use commas (,) to separate labels. The values are UTF-8-encoded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListAssetList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListAssetList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": [
      "value1"
    ],
    "category_id": 1,
    "end_time": "value",
    "media_type": [
      "value1"
    ],
    "order": "value",
    "page": 1,
    "query_string": "value",
    "size": 1,
    "start_time": "value",
    "status": [
      "value1"
    ],
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListAssetList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of media files
    
    > Currently, statistics about up to 20,000 media files can be collected. To query the total number of media files, submit a service ticket.
  assets.[N].asset_id
    string    Media file ID.
  assets.[N].title
    string    Media file title. The value is UTF-8-encoded and cannot exceed 128 characters.
  assets.[N].description
    string    Media file description. The value contains a maximum of 1024 characters.
  assets.[N].duration
    integer    Media file duration
    
    Unit: second
  assets.[N].duration_ms
    integer    Video duration, in milliseconds.
  assets.[N].size
    integer    Media file size
    
    Unit: byte
  assets.[N].original_url
    string    Original streaming URL
  assets.[N].category
    string    Media file category name
  assets.[N].covers.[N].cover_url
    string    URL for downloading the thumbnail file
  assets.[N].create_time
    string    Time when the media file was created.
    
    The format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  assets.[N].asset_status
    string    Media file status
    
    Possible values:
    - CREATING: The file is being uploaded.
    - FAILED: Upload failed.
    - CREATED: The file has been uploaded.
    - PUBLISHED: The file has been published.
    - DELETED: The file has been deleted.
  assets.[N].transcode_status
    string    Transcoding status.
    
    Possible values:
    - UN_TRANSCODE: The file has not been transcoded.
    - WAITING_TRANSCODE: The file is to be transcoded.
    - TRANSCODING: The file is being transcoded.
    - TRANSCODE_SUCCEED: Transcoding succeeded.
    - TRANSCODE_FAILED: Transcoding failed.
  assets.[N].thumbnail_status
    string    Snapshot status
    
    Possible values:
    - UN_THUMBNAIL: Snapshot capturing is not performed.
    - THUMBNAILING: Snapshot capturing is being performed.
    - THUMBNAIL_SUCCEED: Snapshot capturing succeeded.
    - THUMBNAIL_FAILED: Snapshot capturing failed.
  assets.[N].review_status
    string    Content review status
    
    Possible values:
    - UN_REVIEW: The file has not been reviewed.
    - REVIEWING: The file is being reviewed.
    - REVIEW_SUSPICIOUS: The file needs to be manually reviewed.
    - REVIEW_PASSED: The file is approved.
    - REVIEW_FAILED: The file is not approved.
    - REVIEW_BLOCKED: The file has been blocked.
  assets.[N].exec_desc
    string    Execution description of media file tasks
    
    Example:
    - asset_exec_desc: upload success: execution description of file upload tasks
    - transcode_exec_desc: transcode success: execution description of transcoding tasks
    - thumbnail_exec_desc: thumbnail failed: execution description of snapshot capturing tasks
    - review_exec_desc: review pass: execution description of review tasks
  assets.[N].media_type
    string    Audio/Video file format
    
    Possible values:
    - Video file formats: MP4, TS, MOV, MXF, MPG, FLV, WMV, AVI, M4V, F4V, and MPEG
    - Audio file formats: MP3, OGG, WAV, WMA, APE, FLAC, AAC, AC3, MMF, AMR, M4A, M4R, WV, and MP2
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assets": [
    {
      "asset_id": "67d1470893419bfcb9663103dd8a66ac",
      "asset_status": "PUBLISHED",
      "category": "Other",
      "covers": [
        {
          "cover_url": "https://355.cdn-vod.huaweicloud.com/asset/67d1470893419bfcb9663103dd8a66ac/cover/Cover0.jpg"
        }
      ],
      "create_time": "20190625020756",
      "duration": 60,
      "duration_ms": 60000,
      "exec_desc": "asset_exec_desc:Asset meta is\npublished;transcode_exec_desc:Transcode success;",
      "media_type": "MP4",
      "review_status": "UN_REVIEW",
      "size": 12881945,
      "thumbnail_status": "UN_THUMBNAIL",
      "title": "video.mp4",
      "transcode_status": "TRANSCODE_SUCCEED"
    }
  ],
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
