# ShowAutoScalingPolicyDetail

This API is used to obtain details about an automatic scaling policy.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/models/{{model_id}}/auto-scaling-policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --model_id
    required    string    path    Model ID.
  --policy_id
    required    string    path    Indicates the ID of the automatic scaling policy.
  --service_id
    required    string    path    Service ID.
```

## Examples

```bash
hcloud ModelArts ShowAutoScalingPolicyDetail --cli-profile=profileName --project_id=value --model_id=value --policy_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workspace_id
    string    Workspace ID. The default value is 0, indicating the default workspace.
  policy_name
    string    Specifies the name of the automatic scaling policy.
  policy_id
    string    Specifies the ID of an automatic scaling policy.
  policy_type
    string    Specifies the automatic scaling policy type. Currently, the parameter value can only be cron, indicating the scheduled scaling policy.
  created_at
    string    Update time. The format is YYYY-MM-DDThh:mm:ss UTC time.
  updated_at
    string    Update time, in YYYY-MM-DDThh:mm:ss (UTC) format.
  rules.[N].rule_name
    string    Specifies the name of an automatic scaling rule.
  rules.[N].schedule
    string    Indicates the running time and period of a task in a scheduled auto scaling policy.
  rules.[N].target_replicas
    integer    Specifies the number of instances to be automatically scaled in or out.
  rules.[N].disable
    boolean    Indicates whether a rule is disabled. The options are as follows:
    - true: The rule is disabled.
    - false: The rule is enabled.
  rules.[N].status
    string    Latest status of a rule. The options are as follows:
    - creating: The rule is being created.
    - creation-succeed: The rule is successfully created.
    - creation-failed: The rule fails to be created.
    - trigger-succeed: The rule is successfully triggered.
    - trigger-failed: The rule fails to be triggered.
  rules.[N].trigger_time
    string    Last time the rule was triggered.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2024-01-01T00:00:00Z,",
  "policy_id": "a9c8efe54f584caaa087725895a746b5",
  "policy_name": "autoscalingtest001",
  "policy_type": "cron",
  "rules": [
    {
      "disable": false,
      "rule_name": "autoscalingrule001",
      "schedule": "0 0 * * *",
      "status": "trigger-succeed",
      "target_replicas": 2,
      "trigger_time": "2024-01-02T00:00:00"
    }
  ],
  "updated_at": "2024-01-01T00:00:00Z,",
  "workspace_id": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
