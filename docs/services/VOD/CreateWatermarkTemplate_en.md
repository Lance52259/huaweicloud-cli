# CreateWatermarkTemplate

Creates a watermark template

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/template/watermark`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --name
    required    string    body    Watermark template name
  --type
    required    string    body    Watermark image format
  --dx
    optional    string    body    Horizontal offset of the watermark image relative to the output video. The default value is 0.
  --dy
    optional    string    body    Vertical offset of the watermark image relative to the output video. The default value is 0.
  --height
    optional    string    body    Watermark image height
  --image_process
    optional    string    body    This parameter is used when **type** is set to **Image**.
    
    Possible values:
    - Original: Only simple scaling is performed.
    - Transparent: The background color is transparent.
    - Grayed: The color image turns gray.
  --md5
    optional    string    body    MD5 value of a watermark image
  --position
    optional    string    body    Watermark position
  --timeline_duration
    optional    string    body    Watermark duration, which is used together with "timeline_start"
    Value range: (0, END - start time]. END indicates the video end time.
    Unit: second
    Default value: END
  --timeline_start
    optional    string    body    Watermark start time, which is used together with **timeline_duration**
    Value range: [0, END). END indicates the video end time.
    Unit: second
  --watermark_type
    optional    string    body    Watermark type, which can only be set to **Image**.
  --width
    optional    string    body    Watermark image width
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateWatermarkTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateWatermarkTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dx": "string",
    "dy": "string",
    "height": "string",
    "image_process": "ORIGINAL",
    "md5": "string",
    "name": "string",
    "position": "TOPRIGHT",
    "timeline_duration": "string",
    "timeline_start": "string",
    "type": "string",
    "watermark_type": "IMAGE",
    "width": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD CreateWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Watermark configuration template ID<br/>
  upload_url
    string    URL for uploading a watermark image<br/>
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "a52ba84366abebb4c4614e1b16973549",
  "upload_url": "https://vod-bucket-26-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/05ab5cef408026f22f62c018de60cf2e/a52ba84366abebb4c4614e1b16973549/watermark.png?AWSAccessKeyId=MZH0LUL329N1SSXNB3S4\u0026Expires=1625479312\u0026Signature=eF9ERWN5QwuZFUfPdoddHW64Vro%3D"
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
