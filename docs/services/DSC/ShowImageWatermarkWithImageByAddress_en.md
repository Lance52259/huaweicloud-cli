# ShowImageWatermarkWithImageByAddress

This API is used to extract invisible image watermarks from images whose storage address is specified (only a Huawei Cloud OBS path is supported).DSC returns the watermark images in a specified storeage location (an OBS path). The supported image format is .jpg, .jpeg, .jpe, .png, .bmp, .dib, .rle, .tiff, .tif, .ppm, .webp, .tga, .tpic, and .gif.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image-address/watermark/extract-image`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_watermark
    required    string    body    Storage address of the extracted image watermark. The format requirements are the same as those of src_file.
  --region_id
    required    string    body    ID of the region where the project is located, for example, xx-xx-1.
  --src_file
    required    string    body    Address of the image from which the image watermark is to be extracted. Currently, only Huawei Cloud OBS objects are supported. The format is obs://bucket/object, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.png.
```

## Examples

```bash
hcloud DSC ShowImageWatermarkWithImageByAddress --cli-profile=profileName --project_id=value --image_watermark=value --region_id=value --src_file=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  region_id
    string    ID of the region where the current project is located, for example, xx-xx-1.
  image_watermark
    string    Storage address of the extracted image watermark. Currently, only Huawei Cloud OBS objects are supported. The format is obs://bucket/object, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.png.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_watermark": "obs://hwbucket/watermarkfile/mark.png",
  "region_id": "xx-xx-1"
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
