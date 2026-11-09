# CreateAssetProcessTask

Transcodes, captures snapshots of, or encrypts a video. You can start one or multiple operations at a time.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/process`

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
  --auto_encrypt
    optional    integer    body    Whether to automatically encrypt a file
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0
    
    A file must be encrypted and transcoded at the same time. When encryption is required, the transcoding parameter cannot be empty and the output file must be in HLS format.
  --subtitle_id.[N]
    optional    array<integer>    body    Subtitle file ID
    
    >
    This parameter is valid only when the subtitles parameter is specified during [Uploading Media Files to VOD](https://support.huaweicloud.com/en-us/api-vod/vod_04_0196.html).
  --template_group_name
    optional    string    body    Transcoding template group name
    If this parameter is specified, the specified transcoding template is used to transcode the uploaded audio/video. You can configure a transcoding template on the VOD console. For details, see [Transcoding Settings](https://support.huaweicloud.com/en-us/usermanual-vod/vod_01_0072.html).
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateAssetProcessTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateAssetProcessTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id": "string",
    "auto_encrypt": 0,
    "subtitle_id": [
      {}
    ],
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
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD CreateAssetProcessTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  asset_id
    string    Media file ID.
  thumbnail_task_id
    string    Snapshot task ID. This parameter is returned only in the multi-snapshot scenario.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "asset_id": "b4f39691d66cc0ef75d62ee567146e11"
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
