# ShowScalingPolicy

Queries auto scaling policies of a server group. If no policy is configured for the server, the default policy is returned.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/scaling-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    query    Unique ID of a server group.
```

## Examples

```bash
hcloud WorkspaceApp ShowScalingPolicy --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable
    boolean    Indicates whether to enable the policy. The policy is enabled by default.
    true: yes
    false: disabled.
  max_scaling_amount
    integer    Maximum number of servers whose capacity can be expanded.
  single_expansion_count
    integer    Maximum number of servers whose capacity can be expanded at a time.
  scaling_policy_by_session.session_usage_threshold
    integer    Total session usage of a group (capacity expansion after the threshold is reached).
  scaling_policy_by_session.shrink_after_session_idle_minutes
    integer    Releases instances that have no session connection within a specified period.
  scaling_policy_by_resource.cpu_usage_threshold
    integer    Total CPU usage of a group (scale-out is performed when the threshold is reached).
  scaling_policy_by_resource.mem_usage_threshold
    integer    Total memory usage of a group (scale-out is performed when the threshold is reached).
  scaling_policy_by_resource.gpu_usage_threshold
    integer    Total GPU usage of a group (scale-out is performed when the threshold is reached).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable": true,
  "max_scaling_amount": 10,
  "scaling_policy_by_resource": {
    "cpu_usage_threshold": 85,
    "gpu_usage_threshold": 55,
    "mem_usage_threshold": 60
  },
  "scaling_policy_by_session": {
    "session_usage_threshold": 85,
    "shrink_after_session_idle_minutes": 60
  },
  "single_expansion_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
