# UpdateWatermarkTemplate

Modifies a watermark template


- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/template/watermark`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --id
    required    string    body    Watermark template configuration ID<br/>
  --name
    required    string    body    Watermark template name<br/>
  --dx
    optional    string    body    Horizontal offset of the watermark image relative to the output video. The default value is 0.<br/>
  --dy
    optional    string    body    Vertical offset of the watermark image relative to the output video. The default value is 0.<br/>
  --height
    optional    string    body    Watermark image height<br/>
  --image_process
    optional    string    body    This parameter is used when **type** is set to **Image**.
        
    Possible values:
    - Original: Only simple scaling is performed.
    - Transparent: The background color is transparent.
    - Grayed: The color image turns gray.
  --position
    optional    string    body    Watermark position<br/>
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
    optional    string    body    Watermark type, which can only be an image.<br/>
  --width
    optional    string    body    Watermark image width<br/>
```

## Examples

1. Run `hcloud VOD UpdateWatermarkTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateWatermarkTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dx": "value",
    "dy": "value",
    "height": "value",
    "id": "value",
    "image_process": "value",
    "name": "value",
    "position": "value",
    "timeline_duration": "value",
    "timeline_start": "value",
    "watermark_type": "value",
    "width": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
