# CreateDocWatermarkByAddress

This API is used to inject visible text watermarks, invisible text watermarks, or visible image watermarks into Word (.docx), PPT (.pptx), Excel (.xlsx), and PDF (.pdf)* documents. You need to pass a document address (currently, only OBS is supported) and watermark information to this API. DSC returns the storage address of the watermarked document.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/doc-address/watermark/embed`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --doc_type
    required    string    body    Type of the document to be watermarked
  --region_id
    required    string    body    ID of the region where the project is located, for example, xx-xx-1.
  --src_file
    required    string    body    Address of the document to which the watermark is to be added. Currently, only Huawei Cloud OBS objects are supported. The format is **obs://bucket/object**, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.png.
  --blind_watermark
    optional    string    body    Content of the invisible text watermark. Either blind_watermark or visible_watermark must be set.
  --dst_file
    optional    string    body    Storage address of the watermarked document. The format and requirements are the same as those of the src_file field. If this field is not set, the value of src_file is used by default. In this case, the original file is overwritten after the watermark is added.
  --file_password
    optional    string    body    Password for reading the file to be watermarked, which can contain a maximum of 256 characters. If an Office Word document requires a password for read or domain control, you need to enter the password to open the file.
  --front
    optional    integer    body    Font size of a visible watermark. The value range is [1, 100], and the default value is 50.
  --image_mark
    optional    string    body    Address of document to be injected with a visible image watermark. The field format must be the same as that of src_file. The image file must be in PNG or JPG format. Otherwise, an error is returned. The image file size cannot exceed 1 MB.
  --marked_file_password
    optional    string    body    Password for a watermarked document, which can contain a maximum of 256 characters. By default, the document does not have a password.
  --opacity
    optional    number    body    Transparency of a visible watermark. The value range is [0, 1], and the default value is 0.3.
  --readonly_password
    optional    string    body    Read-only password for a watermarked document, which can contain a maximum of 256 characters. By default, the document does not have a read-only password.
  --rotation
    optional    integer    body    Font angle of a visible watermark, in anticlockwise direction. The value range is [0, 90], and the default value is 45.
  --visible_type
    optional    string    body    Whether the visible watermark is of the text or image type. If the default value TEXT is used, you need to set visible_watermark to specify a visible text watermark. If this parameter is set to IMAGE, you need to set image_watermark to specify the address of an image watermark. In this case, the visible_watermark, font_size, rotation, and opacity fields will not take effect.
  --visible_watermark
    optional    string    body    Content of the visible text watermark. Either blind_watermark or visible_watermark must be set.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC CreateDocWatermarkByAddress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateDocWatermarkByAddress --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "blind_watermark": "string",
    "doc_type": "WORD",
    "dst_file": "string",
    "file_password": "string",
    "front": 0,
    "image_mark": "string",
    "marked_file_password": "string",
    "opacity": 0,
    "readonly_password": "string",
    "region_id": "string",
    "rotation": 0,
    "src_file": "string",
    "visible_type": "TEXT",
    "visible_watermark": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC CreateDocWatermarkByAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  region_id
    string    ID of the region where the current project is located, for example, xx-xx-1.
  watermarked_file
    string    Address of the document to which the watermark is to be added. Currently, only Huawei Cloud OBS objects are supported. The format is **obs://bucket/object**, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.doc.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region_id": "xx-xx-1",
  "watermarked_file": "obs://hwbucket/hwinfo/hw.docx"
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
