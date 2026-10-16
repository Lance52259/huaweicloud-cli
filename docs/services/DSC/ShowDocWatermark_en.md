# ShowDocWatermark

This API is used to extract invisible watermarks from Word (.docx), PPT (.pptx), Excel (.xlsx), and PDF (.pdf) files. You need to pass watermarked formData files to this API, DSC returns extracted text watermarks in JSON format.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/doc/watermark/extract`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --doc_type
    required    string    formData    Type of the document from which a watermark needs to be extracted.
  --file
    required    file    formData    File to be uploaded for watermark extraction.
  --file_password
    optional    string    formData    Password for opening a file, which can contain a maximum of 256 characters. Opening a watermarked file does not require a password. If an Office Word document requires a password for read or domain control, you need to enter the password to open the file.
```

## Examples

1. Run `hcloud DSC ShowDocWatermark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowDocWatermark --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "doc_type": "value",
    "file": "path/to/file",
    "file_password": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC ShowDocWatermark --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "DSC.00000007",
  "error_msg": "File format error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
