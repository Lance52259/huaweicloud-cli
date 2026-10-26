# StartApprovalTask

Approval task.
The sample for curl:
```
curl -i -H "Accept: application/json" -X PUT "https://accessip:port/rest/approval/v3.0/tasks"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/approval/v3.0/tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --comments
    optional    string    body    Indicates the approval comment, which can contain 1 to 1024 characters.
  --result
    optional    string    body    Indicates the approval result, which can contain 1 to 36 characters.
  --step_users.[N].approval_user_id
    optional    string    body    Indicates the ID of an approver on the approval node. which can contain a maximum of 36 characters. Only lowercase letters, digits, underscores (_), and hyphens (-) are allowed.
  --step_users.[N].approval_user_name
    optional    string    body    Indicates the name of an approver on the approval node.
    A string of 5 to 32 characters that can contain digits, letters, underscores (_), at sign (@), or periods (.). The username must start with a letter, underscore (_), or period (.).
  --step_users.[N].vdc_id
    optional    string    body    Indicates the ID of the VDC to which a user on an approval node belongs.
    which can contain a maximum of 36 characters. Only lowercase letters, digits, underscores (_), and hyphens (-) are allowed.
  --step_users.[N].vdc_name
    optional    string    body    Indicates the name of the VDC to which a user on an approval node belongs.
    A string of 1 to 64 characters that can contain case insensitive letters, digits, and underscores (_), and cannot start with a digit, op_ or shadow_.
  --task_id.[N]
    optional    array<string>    body    Indicates the task IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS StartApprovalTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS StartApprovalTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "comments": "value",
    "result": "value",
    "step_users": [
      {
        "approval_user_id": "value",
        "approval_user_name": "value",
        "vdc_id": "value",
        "vdc_name": "value"
      }
    ],
    "task_id": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS StartApprovalTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
