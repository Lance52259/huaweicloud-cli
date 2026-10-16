# RunObjectDetection

This API is used to detect objects.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image/object-detection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    path    Industry type. Currently, only **furniture** is supported.
  --image
    optional    string    body    Base64 string of an image. The supported image formats include JPG, PNG, and BMP.
  --type
    optional    string    body    Industry type. Currently, only **furniture** is supported.
```

## Examples

```bash
hcloud ImageSearch RunObjectDetection/v1 --cli-profile=profileName --project_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.boxes.[N].x
    integer    X coordinate of the upper left corner.
  result.boxes.[N].y
    integer    Y coordinate of the upper left corner.
  result.boxes.[N].width
    integer    Width.
  result.boxes.[N].height
    integer    Height.
  result.boxes.[N].category
    string    Category.
  result.boxes.[N].score
    number    Confidence score. A value close to 1 indicates high confidence.
  result.image_width
    integer    Image width.
  result.image_height
    integer    Image height.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "boxes": [
      {
        "category": "sofa",
        "height": 20,
        "score": 0.91,
        "width": 30,
        "x": 10,
        "y": 20
      },
      {
        "category": "desk_lamp",
        "height": 40,
        "score": 0.9,
        "width": 60,
        "x": 50,
        "y": 60
      }
    ],
    "image_height": 600,
    "image_width": 800
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IS.0494",
  "error_msg": "params error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
