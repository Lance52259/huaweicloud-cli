# UploadApprovalAttachment

Upload attachment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/moapprovalwebsite/v3.0/attachment`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
