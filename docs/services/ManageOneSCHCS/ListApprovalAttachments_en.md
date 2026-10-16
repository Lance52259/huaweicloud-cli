# ListApprovalAttachments

Query the attachment list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/approval/v3.0/attachment`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --object_id
    required    string    query    Indicates the approval object id of the approval task to which the attachment object belongs. The maximum length is 64.
  --object_type
    required    string    query    Indicates the approval object type of the approval task to which the attachment object belongs. The maximum length is 64.
  --file_name
    optional    string    query    Indicates the attachment object name. The maximum length is 512.
  --step_id
    optional    string    query    Indicates the step id of the approval task to which the attachment object belongs. The maximum length is 64.
  --task_id
    optional    string    query    Indicates the approval task to which the attachment object belongs. The maximum length is 64.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListApprovalAttachments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApprovalAttachments --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "file_name": "value",
    "object_id": "value",
    "object_type": "value",
    "step_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApprovalAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachments": [
    {
      "attachement_path": "cmp-sc-attachadm",
      "attachement_type": "png",
      "attachment_id": "ce86bca1-2891-4785-89d1-da525735fb03",
      "attachment_name": "test.png",
      "attachment_size": "64000",
      "create_time": "1722824467811",
      "delete_flag": false,
      "user_id": "5fdf33659cda437f8f41bde9ce23d110"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
