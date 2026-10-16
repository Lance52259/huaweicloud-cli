# CreateAttachment

upload attachment

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/{{ticket_type}}/attachments`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ticket_type
    required    string    path    ticket type
  --file
    required    file    formData    file to be uploaded
```

## Examples

1. Run `hcloud COC CreateAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateAttachment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud COC CreateAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
