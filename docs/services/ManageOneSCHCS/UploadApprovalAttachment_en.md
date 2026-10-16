# UploadApprovalAttachment

Upload attachment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/moapprovalwebsite/v3.0/attachment`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --object_id
    required    string    query    Indicates the approval object id of the approval task to which the attachment object belongs. A maximum of 10 IDs can be separated by commas (,).
  --object_type
    required    string    query    Indicates the approval object type of the approval task to which the attachment object belongs.
  --tiFile
    optional    file    formData    File(Binary). The parameter name tiFile is for reference only and can be customized.
```

## Examples

1. Run `hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "tiFile": "path/to/file"
  },
  "query": {
    "object_id": "value",
    "object_type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachment_id": "06a47945-1d36-4b03-8e6e-3bd3209ed3dd",
  "attachment_name": "example.txt",
  "attachment_size": 0,
  "create_time": 0,
  "delete_flag": false
}
```

## Common Error Codes

No built-in error code data for this service.
