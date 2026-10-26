# CreateExternalCocAttachment

Upload file to server.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/incident/attachments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --file
    required    file    formData    Files to be uploaded must be submitted via form in binary format.
    Supported file types: .jpg, .png, .docx, .txt, .pdf
    Maximum file size: 10MB
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateExternalCocAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateExternalCocAttachment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateExternalCocAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Business code (0 indicates success, other values indicate errors; see error codes for details)
  provider_code
    string    Service code
  msg
    string    Error message (empty if code=0; specific error description if code≠0)
  data.doc_id
    string    Attachment unique ID
  data.doc_name
    string    Attachment file name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "doc_id": "78f86d47-55d6-4e98-ba51-b293ac95bc8a",
    "doc_name": "uploadFile.doc"
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### Error response example (HTTP 400)

```json
{
  "data": null,
  "error_code": "GOM.00007256",
  "error_msg": "param error",
  "provider_code": 49
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
