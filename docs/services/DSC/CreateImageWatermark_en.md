# CreateImageWatermark

This API is used to inject text watermarks or image watermarks into an image. You need to pass an image in formData format to this API. DSC returns the binary stream of the watermarked image. Currently, the supported image formats include *.jpg, .jpeg, .jpe, .png, .bmp, .dib, .rle, .tiff, .tif, .ppm, .webp, .tga, .tpic, and .gif.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image/watermark/embed`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    required    file    formData    Image into which watermarks are to be injected. The width and height must be greater than 512 pixels.
  --blind_watermark
    optional    string    formData    Content of the invisible text watermark, which cannot exceed 32 characters. Currently, only digits and uppercase and lowercase letters are supported. It is used as an alternative of image_watermark.
  --image_watermark
    optional    file    formData    Invisible image watermark file to be injected. It is used as an alternative of blind_watermark.
```

## Examples

1. Run `hcloud DSC CreateImageWatermark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateImageWatermark --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "blind_watermark": "value",
    "file": "path/to/file",
    "image_watermark": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateImageWatermark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\"Watermarked image\"}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DSC.00000007",
  "error_msg": "File format error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
