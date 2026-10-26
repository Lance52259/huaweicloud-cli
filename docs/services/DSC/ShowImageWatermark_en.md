# ShowImageWatermark

This API is used to extract text watermarks from images. You need to pass an image in formData format to this API. DSC returns the extracted invisible text watermarks in JSON format. Currently, the supported image formats include .jpg, .jpeg, .jpe, .png, .bmp, .dib, .rle, .tiff, .tif, .ppm, .webp, .tga, .tpic, and .gif.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image/watermark/extract`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    required    file    formData    Image from which invisible watermarks are to be extracted.
  --mark_len
    optional    string    formData    Length of the watermark to be extracted. The length of mark_len is greater than 0 and less than 32.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ShowImageWatermark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowImageWatermark --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC ShowImageWatermark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
