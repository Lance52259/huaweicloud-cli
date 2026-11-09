# CreateAssetEditTask

This API is used to create an editing task.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1/{{project_id}}/asset/editing/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --inputs.[N].asset_id
    required    string    body    Media asset ID.
  --inputs.[N].timeline_end
    required    string    body    Editing end time, in seconds. The maximum length is 32 characters.
  --inputs.[N].timeline_start
    required    string    body    Editing start time, in seconds. The maximum length is 32 characters.
  --editing_settings.format
    optional    string    body    Output container format. The options are **HLS**, **MP4** (default), **MP3**, **MOV**, **FLV**, and **AVI**.
    Videos cannot be output to audio container formats.
  --editing_settings.height
    optional    integer    body    Output height or short side. The value must be an integer. If a decimal is provided, only the integer part is used. The default value is **0**, indicating the source aspect ratio is followed.
    
    - If both **width** and **height** are **0**, the source resolution is maintained.
    - If **width** is **0** but **height** is not **0**, the width is scaled proportionally based on the source aspect ratio.
    - If **width** is not **0** but **height** is **0**, the height is scaled proportionally based on the source aspect ratio.
    - If neither **width** nor **height** is **0**, the specified resolution is used.
    - For H.264, the height ranges from 32 to 2,880.
    - For H.265, the height ranges from 160 to 2,880.
  --editing_settings.reference
    optional    string    body    Output reference benchmark, which is optional. The default value is **NONE**.
    
    - **NONE**: uses the resolution of the first input. The bitrate scales adaptively based on the output resolution.
    - **MAX_BITRATE**: uses the highest bitrate found among all inputs.
    - **MAX_RESOLUTION**: uses the highest resolution among all inputs.
  --editing_settings.resolution_adaptation
    optional    boolean    body    Resolution adaptation policy. The options are **true** (default) and **false**.
    If it is set to **true**, **width** indicates the long side, and **height** indicates the short side.
    If it is set to **false**, **width** indicates the width, and **height** indicates the height.
  --editing_settings.resolution_upsample
    optional    boolean    body    Resolution upsampling. The options are **true** and **false** (default). If this parameter is set to **false**, the output follows the input resolution.
  --editing_settings.video_codec
    optional    integer    body    Video codec.
    Options:
    - **1**: VIDEO_CODEC_H264
    - **2**: VIDEO_CODEC_H265
  --editing_settings.width
    optional    integer    body    Output width or long side. The value must be an integer. If a decimal is provided, only the integer part is used. The default value is **0**, indicating the source aspect ratio is followed.
    
    - If both **width** and **height** are **0**, the source resolution is maintained.
    - If **width** is **0** but **height** is not **0**, the width is scaled proportionally based on the source aspect ratio.
    - If **width** is not **0** but **height** is **0**, the height is scaled proportionally based on the source aspect ratio.
    - If neither **width** nor **height** is **0**, the specified resolution is used.
    - For H.264, the width ranges from 32 to 4,096.
    - For H.265, the width ranges from 160 to 4,096.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateAssetEditTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateAssetEditTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "editing_settings": {
      "format": "MP4",
      "height": 0,
      "reference": "NONE",
      "resolution_adaptation": true,
      "resolution_upsample": true,
      "video_codec": 0,
      "width": 0
    },
    "inputs": [
      {
        "asset_id": "string",
        "timeline_end": "string",
        "timeline_start": "string"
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
hcloud VOD CreateAssetEditTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Editing task ID.
  asset_id
    string    Media asset ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "string",
  "task_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
