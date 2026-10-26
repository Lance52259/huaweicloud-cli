# CreateDocWatermark

This API is used to inject invisible text watermarks, visible text watermarks, or visible image watermarks into Word (.docx), PPT (.pptx), Excel (.xlsx), and PDF (.pdf) files. You need to pass file and watermark information in formData format to this API, DSC returns the binary stream of the watermarked file.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/doc/watermark/embed`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --doc_type
    required    string    formData    Type of the document into which a watermark is injected.
  --file
    required    file    formData    Document into which a watermark is injected.
  --blind_watermark
    optional    string    formData    Invisible watermark content.
  --file_password
    optional    string    formData    This API is used to read file passwords, which can contain a maximum of 256 characters. If an Office Word document requires a password for read or domain control, you need to enter the password to open the file.
  --font_size
    optional    string    formData    Font size of a visible watermark. The value ranges from 1 to 100, and the default value is 50.
  --image_mark
    optional    file    formData    Image added in the document as the watermark. The image must be in the PNG or JPG format and cannot exceed 1 MB. The value of name in Content-Disposition in the API request must be set to image_mark.
  --marked_file_password
    optional    string    formData    This API is used to set a password for the file after the watermark is added. The maximum length is 256 characters. The file is not encrypted by default and does not require a password.
  --opacity
    optional    string    formData    Transparency of a visible watermark. The value range is [0, 1], and the default value is 0.3.
  --readonly_password
    optional    string    formData    This API is used to set a password for reading the file after the watermark is added. The maximum length is 256 characters. By default, the file is not encrypted for reading and does not require a password.
  --rotation
    optional    string    formData    Font angle of a visible watermark, in anticlockwise direction. The value range is [0, 90], and the default value is 45.
  --visible_type
    optional    string    formData    Type of visible watermark. The default value of this field is TEXT.
    
    When this field is set to IMAGE:
    - the image must be in the PNG or JPG format and cannot exceed 1 MB,
    - the value of name in Content-Disposition in the API request must be set to image_mark,
    - the fields visible_watermark, font_size, rotation, and opacity will not take effect.
  --visible_watermark
    optional    string    formData    Visible watermark content.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC CreateDocWatermark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateDocWatermark --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "blind_watermark": "value",
    "doc_type": "value",
    "file": "path/to/file",
    "file_password": "value",
    "font_size": "value",
    "image_mark": "path/to/file",
    "marked_file_password": "value",
    "opacity": "value",
    "readonly_password": "value",
    "rotation": "value",
    "visible_type": "value",
    "visible_watermark": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC CreateDocWatermark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\"Watermarked document\"}"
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
