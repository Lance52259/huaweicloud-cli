# UpdateQualityEnhanceTemplate



- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/template/qualityenhance`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --template.template_description
    optional    string    body    -
  --template.template_name
    optional    string    body    -
  --template.video.video_contrast.brightness
    optional    string    body    -
  --template.video.video_contrast.contrast
    optional    string    body    -
  --template.video.video_contrast.execution_order
    optional    integer    body    -
  --template.video.video_contrast.name
    optional    string    body    -
  --template.video.video_deblock.execution_order
    optional    integer    body    -
  --template.video.video_deblock.name
    optional    string    body    -
  --template.video.video_denoise.execution_order
    optional    integer    body    -
  --template.video.video_denoise.name
    optional    string    body    -
  --template.video.video_saturation.execution_order
    optional    integer    body    -
  --template.video.video_saturation.name
    optional    string    body    -
  --template.video.video_saturation.saturation
    optional    string    body    -
  --template.video.video_sharp.amount
    optional    string    body    -
  --template.video.video_sharp.execution_order
    optional    integer    body    -
  --template.video.video_sharp.name
    optional    string    body    -
  --template.video.video_superresolution.execution_order
    optional    integer    body    -
  --template.video.video_superresolution.name
    optional    string    body    -
  --template.video.video_superresolution.scale
    optional    string    body    -
  --template_id
    optional    integer    body    -
```

## Examples

1. Run `hcloud MPC UpdateQualityEnhanceTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC UpdateQualityEnhanceTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "template": {
      "template_description": "value",
      "template_name": "value",
      "video": {
        "video_contrast": {
          "brightness": "value",
          "contrast": "value",
          "execution_order": 1,
          "name": "value"
        },
        "video_deblock": {
          "execution_order": 1,
          "name": "value"
        },
        "video_denoise": {
          "execution_order": 1,
          "name": "value"
        },
        "video_saturation": {
          "execution_order": 1,
          "name": "value",
          "saturation": "value"
        },
        "video_sharp": {
          "amount": "value",
          "execution_order": 1,
          "name": "value"
        },
        "video_superresolution": {
          "execution_order": 1,
          "name": "value",
          "scale": "value"
        }
      }
    },
    "template_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC UpdateQualityEnhanceTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
