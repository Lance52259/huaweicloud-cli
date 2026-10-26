# ListQualityEnhanceTemplate



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/template/qualityenhance`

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
  --page
    optional    integer    query    -
  --size
    optional    integer    query    -
  --template_id
    optional    array<integer>    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListQualityEnhanceTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListQualityEnhanceTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "template_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListQualityEnhanceTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_array.[N].template_id
    integer    -
  task_array.[N].template.template_name
    string    -
  task_array.[N].template.template_description
    string    -
  task_array.[N].template.video.video_denoise.name
    string    -
  task_array.[N].template.video.video_denoise.execution_order
    integer    -
  task_array.[N].template.video.video_sharp.name
    string    -
  task_array.[N].template.video.video_sharp.execution_order
    integer    -
  task_array.[N].template.video.video_sharp.amount
    string    -
  task_array.[N].template.video.video_contrast.name
    string    -
  task_array.[N].template.video.video_contrast.execution_order
    integer    -
  task_array.[N].template.video.video_contrast.contrast
    string    -
  task_array.[N].template.video.video_contrast.brightness
    string    -
  task_array.[N].template.video.video_superresolution.name
    string    -
  task_array.[N].template.video.video_superresolution.execution_order
    integer    -
  task_array.[N].template.video.video_superresolution.scale
    string    -
  task_array.[N].template.video.video_deblock.name
    string    -
  task_array.[N].template.video.video_deblock.execution_order
    integer    -
  task_array.[N].template.video.video_saturation.name
    string    -
  task_array.[N].template.video.video_saturation.execution_order
    integer    -
  task_array.[N].template.video.video_saturation.saturation
    string    -
  task_array.[N].error.code
    string    Error code
  task_array.[N].error.msg
    string    Error description
  total
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_array": [
    {
      "error": {
        "code": "string",
        "msg": "string"
      },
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
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
