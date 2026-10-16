# CreateImageWatermarkByAddress

This API is used to inject invisible text watermarks or invisible image watermarks into an image whose storage address is specified (only a Huawei Cloud OBS path is supported). DSC returns the injected watermark in a specified storage location (an OBS path). The supported image formats include .jpg, .jpeg, .jpe, .png, .bmp, .dib, .rle, .tiff, .tif, .ppm, .webp, .tga, .tpic, and .gif.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image-address/watermark/embed`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region_id
    required    string    body    ID of the region where the current project is located, for example, xx-xx-1.
  --src_file
    required    string    body    Address of the image to be watermarked. Currently, only Huawei Cloud OBS files are supported. The format is obs://bucket/object, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.png.
  --blind_watermark
    optional    string    body    Content of the invisible text watermark, which cannot exceed 32 characters. Currently, only digits and uppercase and lowercase letters are supported. Either this parameter or image_watermark must be set.
  --dst_file
    optional    string    body    Storage address of the watermarked image. The format and requirements are the same as those of the src_file field. If this field is not set, the value of src_file is used by default, that is, the original file is overwritten after the watermark is added.
  --image_watermark
    optional    string    body    Address of the invisible image watermark. Its format requirements are the same as those of src_file. Either image_watermark or blind_watermark must be set. If both are set, only image_watermark takes effect.
```

## Examples

1. Run `hcloud DSC CreateImageWatermarkByAddress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateImageWatermarkByAddress --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "blind_watermark": "value",
    "dst_file": "value",
    "image_watermark": "value",
    "region_id": "value",
    "src_file": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateImageWatermarkByAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  region_id
    string    ID of the region where the current project is located, for example, xx-xx-1.
  watermarked_file
    string    Address of the watermarked image on OBS. Currently, only Huawei Cloud OBS files are supported. The format is obs://bucket/object, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.png.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region_id": "xx-xx-1",
  "watermarked_file": "obs://hwbucket/test.png"
}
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
