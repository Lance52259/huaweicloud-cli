# CreateAttachment

upload attachment

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/{{ticket_type}}/attachments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_type
    required    string    path    ticket type
  --file
    required    file    formData    file to be uploaded
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateAttachment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "ticket_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateAttachment --cli-profile=profileName --cli-jsonInput=request.json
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
  name
    string    file name
  id
    string    file id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "0",
  "data": {
    "doc_id": "string",
    "doc_name": "string"
  },
  "id": "string",
  "msg": null,
  "name": "string",
  "provider_code": "049"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
