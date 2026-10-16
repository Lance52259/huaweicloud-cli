# ShowImageWatermarkByAddress

This API is used to extract invisible text watermarks from an image whose storage address is specified (only a Huawei Cloud OBS path is supported). The supported image formats include .jpg, .jpeg, .jpe, .png, .bmp, .dib, .rle, .tiff, .tif, .ppm, .webp, .tga, .tpic, and .gif.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image-address/watermark/extract`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region_id
    required    string    body    ID of the region where the project is located, for example, xx-xx-1.
  --src_file
    required    string    body    Address of the image from which the text watermark is to be extracted. Currently, only Huawei Cloud OBS objects are supported. The format is obs://bucket/object, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.png, where obs:// indicates OBS, hwbucket indicates the bucket name, and hwinfo/hw.png indicates the full path name of the object.
  --mark_len
    optional    integer    body    Length of the watermark to be extracted. The value ranges from 0 to 32. This parameter improves watermark extraction performance.
```

## Examples

```bash
hcloud DSC ShowImageWatermarkByAddress --cli-profile=profileName --project_id=value --region_id=value --src_file=value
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
