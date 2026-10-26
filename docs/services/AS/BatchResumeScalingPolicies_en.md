# BatchResumeScalingPolicies

This interface is used to enable, disable, or delete AS policies in batches.A batch operation can be performed on a maximum of 20 AS policies at a time.

- Service: AS (AS)
- API Version: v1
- Request: `POST 02 /autoscaling-api/v1/{{project_id}}/scaling_policies/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Specifies an action to be performed on AS policies in batches. The options are as follows:delete: deletes AS policies.resume: enables AS policies.pause: disables AS policies.
  --scaling_policy_id.[N]
    required    array<string>    body    Specifies the AS policy ID.
  --delete_alarm
    optional    string    body    Specifies whether to delete the alarm rule used by the alarm policy. The value can be yes or no (default).This parameter is available only when action is set to delete.
  --force_delete
    optional    string    body    Specifies whether to forcibly delete an AS policy. If the value is set to no, in-progress AS policies cannot be deleted. Options:no (default): indicates that the AS policy is not forcibly deleted.yes: indicates that the AS policy is forcibly deleted.This parameter is available only when action is set to delete.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS BatchResumeScalingPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS BatchResumeScalingPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "delete_alarm": "value",
    "force_delete": "value",
    "scaling_policy_id": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS BatchResumeScalingPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
