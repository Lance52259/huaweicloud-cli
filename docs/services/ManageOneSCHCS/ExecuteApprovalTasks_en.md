# ExecuteApprovalTasks

Approval task.
The sample for curl:
```
curl -i -H "Accept: application/json" -X PUT "https://accessip:port/rest/approval/v3.0/tasks/batch"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/approval/v3.0/tasks/batch`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --action
    required    string    body    Indicates the approval action, which can contain 1 to 36 characters.
  --task_id.[N]
    required    array<string>    body    Indicates the task IDs.
  --reason
    optional    string    body    Indicates the approval reason.
  --target_users.[N].approval_user_id
    optional    string    body    Indicates the ID of an approver on the approval node. which can contain a maximum of 36 characters. Only lowercase letters, digits, underscores (_), and hyphens (-) are allowed.
  --target_users.[N].approval_user_name
    optional    string    body    Indicates the name of an approver on the approval node.
    A string of 5 to 32 characters that can contain digits, letters, underscores (_), at sign (@), or periods (.). The username must start with a letter, underscore (_), or period (.).
  --target_users.[N].vdc_id
    optional    string    body    Indicates the ID of the VDC to which a user on an approval node belongs.
    which can contain a maximum of 36 characters. Only lowercase letters, digits, underscores (_), and hyphens (-) are allowed.
  --target_users.[N].vdc_name
    optional    string    body    Indicates the name of the VDC to which a user on an approval node belongs.
    A string of 1 to 64 characters that can contain case insensitive letters, digits, and underscores (_), and cannot start with a digit, op_ or shadow_.
  --task_key
    optional    string    body    Indicates the task key.
  --variables.[N].key
    optional    string    body    Indicates the variable name.
  --variables.[N].value
    optional    string    body    Indicates the variable name.
```

## Examples

1. Run `hcloud ManageOneSCHCS ExecuteApprovalTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ExecuteApprovalTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "reason": "value",
    "target_users": [
      {
        "approval_user_id": "value",
        "approval_user_name": "value",
        "vdc_id": "value",
        "vdc_name": "value"
      }
    ],
    "task_id": [
      {}
    ],
    "task_key": "value",
    "variables": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS ExecuteApprovalTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batch_id": "1"
}
```

## Common Error Codes

No built-in error code data for this service.
