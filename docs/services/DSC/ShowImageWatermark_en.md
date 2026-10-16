# ShowImageWatermark

This API is used to extract text watermarks from images. You need to pass an image in formData format to this API. DSC returns the extracted invisible text watermarks in JSON format. Currently, the supported image formats include .jpg, .jpeg, .jpe, .png, .bmp, .dib, .rle, .tiff, .tif, .ppm, .webp, .tga, .tpic, and .gif.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image/watermark/extract`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    required    file    formData    Image from which invisible watermarks are to be extracted.
  --mark_len
    optional    string    formData    Length of the watermark to be extracted. The length of mark_len is greater than 0 and less than 32.
```

## Examples

1. Run `hcloud DSC ShowImageWatermark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowImageWatermark --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file",
    "mark_len": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC ShowImageWatermark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  watermark
    string    Invisible watermark. The length cannot exceed 32 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "watermark": "mark!"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DSC.00000007 ",
  "error_msg": "File format error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
