# BatchResumeScalingPolicies

This interface is used to enable, disable, or delete AS policies in batches.A batch operation can be performed on a maximum of 20 AS policies at a time.

- Service: AS (AS)
- API Version: v1
- Request: `POST 02 /autoscaling-api/v1/{{project_id}}/scaling_policies/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud AS BatchResumeScalingPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS BatchResumeScalingPolicies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud AS BatchResumeScalingPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
