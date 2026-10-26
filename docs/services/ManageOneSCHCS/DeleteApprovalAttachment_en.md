# DeleteApprovalAttachment

Delete information about a specific attachment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/approval/v3.0/attachment/{{attachment_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --attachment_id
    required    string    path    Indicates the id of the attachment to be deleted. The maximum length is 36.
  --step_id
    optional    string    query    Indicates the step id of the approval task to which the attachment object belongs. The maximum length is 64.
  --task_id
    optional    string    query    Indicates the approval task to which the attachment object belongs. The maximum length is 64.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteApprovalAttachment --cli-profile=profileName --attachment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
