# CreateWatermarkTemplate

This API is used to create a watermark template.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/template/watermark`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --x-vod-projectId
    optional    string    header    example
  --base
    optional    string    body    Video which the watermark is overlaid on.
    
     Possible values are:
     - input: The watermark is overlaid on the input video. The actual size of the output video is scaled proportionally based on the watermark size.
     - output: The watermark is overlaid on the output file.
  --dx
    optional    string    body    Horizontal offset between the start point of the watermark and the vertex of the output video.
    
    
     Possible values:
    
    
     - Integer: horizontal offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: horizontal offset ratio of the watermark start point to the video width. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video width is 1920 pixels, **dx** is set to **0.1**, and **referpos** is set to **TopRight**, the horizontal offset between the upper right corner of the watermark and the right vertex of the video is 192.
  --dy
    optional    string    body    Vertical offset between the start point of the watermark and the vertex of the output video.
    
    
     - Integer: vertical offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: vertical offset ratio of the watermark start point to the video height. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video height is 1080 pixels, **dy** is set to **0.1**, and **referpos** is set to **TopRight**, the vertical offset between the upper right corner of the watermark and the right vertex of the video is 108.
  --error.code
    optional    string    body    Error code
  --error.msg
    optional    string    body    Error description
  --height
    optional    string    body    Watermark height.
    
     The value can either be a positive integer or a decimal between 0.0 and 1.0.
     - Integer: pixel value of the watermark height (unit: px)The value ranges from 8 to 4,096.
     - Decimal: ratio between the video height and watermark heightA maximum of four decimal places are supported, for example, 0.9999.
  --image_process
    optional    string    body    How the image watermark is processed. This parameter is used only when type is set to Image.
    
     Possible values are:
     - Original: simple scaling
     - Grayed: Turn the color image to gray.
     - Transparent: transparent
  --random_time_max
    optional    string    body    Maximum rotation interval time
    
    Unit: s
  --random_time_min
    optional    string    body    Minimum rotation interval time
    
    Unit: s
  --referpos
    optional    string    body    Watermark position.
    
     Possible values are:
     - TopRight: upper right corner
     - TopLeft: upper left cornerBottom
     - Right: lower right corner
     - BottomLeft: lower left corner
  --template_id
    optional    integer    body    ID of each queried watermark template
  --template_name
    optional    string    body    Name of each queried watermark template
  --timeline_duration
    optional    string    body    How long the watermark lasts, which is used together with timeline_start.
    
     Its value is a digit greater than or equal to 0.
    
     Default value: ToEND
    
     ToEND indicates that the watermark lasts until the end of the video.
  --timeline_start
    optional    string    body    Watermark start time, which is used together with timeline_duration.
    
     Its value is a digit.
    
     Unit: s
  --type
    optional    string    body    Watermark type.
    
     Its value is:
    
     Image: image watermark
  --width
    optional    string    body    Watermark width.
    
     The value can either be a positive integer or a decimal between 0.0 and 1.0.
     - Integer: pixel value of the watermark width (unit: px)The value ranges from 8 to 4,096.
     - Decimal: ratio between the video width and watermark widthA maximum of four decimal places are supported, for example, 0.9999.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateWatermarkTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateWatermarkTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "base": "input",
    "dx": "string",
    "dy": "string",
    "error": {
      "code": "string",
      "msg": "string"
    },
    "height": "string",
    "image_process": "string",
    "random_time_max": "string",
    "random_time_min": "string",
    "referpos": "string",
    "template_id": 0,
    "template_name": "string",
    "timeline_duration": "string",
    "timeline_start": "string",
    "type": "string",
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
hcloud MPC CreateWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    integer    ID of each queried watermark template
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "template_id": 100211
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
