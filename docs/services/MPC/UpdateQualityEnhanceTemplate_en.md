# UpdateQualityEnhanceTemplate



- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/template/qualityenhance`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC UpdateQualityEnhanceTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC UpdateQualityEnhanceTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "template": {
      "template_description": "string",
      "template_name": "string",
      "video": {
        "video_contrast": {
          "brightness": "string",
          "contrast": "string",
          "execution_order": 0,
          "name": "string"
        },
        "video_deblock": {
          "execution_order": 0,
          "name": "string"
        },
        "video_denoise": {
          "execution_order": 0,
          "name": "string"
        },
        "video_saturation": {
          "execution_order": 0,
          "name": "string",
          "saturation": "string"
        },
        "video_sharp": {
          "amount": "string",
          "execution_order": 0,
          "name": "string"
        },
        "video_superresolution": {
          "execution_order": 0,
          "name": "string",
          "scale": "string"
        }
      }
    },
    "template_id": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC UpdateQualityEnhanceTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
