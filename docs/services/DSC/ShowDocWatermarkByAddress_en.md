# ShowDocWatermarkByAddress

This API is used to extract invisible text watermarks from Word (.docx), PPT (.pptx), Excel (.xlsx), and PDF (.pdf) documents. You need to pass the address of a watermarked document (only OBS path is supported) to this API. DSC returns the invisible text watermark extracted from the document in JSON format.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/doc-address/watermark/extract`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --doc_type
    required    string    body    Type of the document whose watermark is to be extracted.
  --region_id
    required    string    body    ID of the region where the project is located, for example, xx-xx-1.
  --src_file
    required    string    body    Address of the document whose text watermark is to be extracted. Currently, only Huawei Cloud OBS objects are supported. The format is obs://bucket/object, where bucket indicates the name of the OBS bucket in the same region as the current project, and object indicates the full path name of the object. For example, obs://hwbucket/hwinfo/hw.doc.
  --file_password
    optional    string    body    Password for opening a file, which can contain a maximum of 256 characters. If an Office Word document requires a password for read or domain control, you need to enter the password to open the file.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ShowDocWatermarkByAddress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowDocWatermarkByAddress --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "doc_type": "WORD",
    "file_password": "string",
    "region_id": "string",
    "src_file": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC ShowDocWatermarkByAddress --cli-profile=profileName --cli-jsonInput=request.json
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
  "watermark": "blind_watermark"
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
