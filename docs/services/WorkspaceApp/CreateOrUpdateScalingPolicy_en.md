# CreateOrUpdateScalingPolicy

Adds or modifies an auto scaling policy. Only pay-per-use servers support this operation.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/scaling-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --max_scaling_amount
    required    integer    body    Maximum number of servers whose capacity can be expanded.
  --scaling_policy_by_session.shrink_after_session_idle_minutes
    required    integer    body    Releases instances that have no session connection within a specified period.
  --server_group_id
    required    string    body    Unique ID of a server group. (This operation is supported only by pay-per-use server groups.).
  --single_expansion_count
    required    integer    body    Maximum number of servers whose capacity can be expanded at a time.
  --enable
    optional    boolean    body    Indicates whether to enable the policy. The policy is enabled by default.
    true: yes
    false: disabled.
  --scaling_policy_by_resource.cpu_usage_threshold
    optional    integer    body    Total CPU usage of a group (scale-out is performed when the threshold is reached).
  --scaling_policy_by_resource.gpu_usage_threshold
    optional    integer    body    Total GPU usage of a group (scale-out is performed when the threshold is reached).
  --scaling_policy_by_resource.mem_usage_threshold
    optional    integer    body    Total memory usage of a group (scale-out is performed when the threshold is reached).
  --scaling_policy_by_session.session_usage_threshold
    optional    integer    body    Total session usage of a group (capacity expansion after the threshold is reached).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateOrUpdateScalingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateOrUpdateScalingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enable": true,
    "max_scaling_amount": 10,
    "scaling_policy_by_resource": {
      "cpu_usage_threshold": 85,
      "gpu_usage_threshold": 85,
      "mem_usage_threshold": 85
    },
    "scaling_policy_by_session": {
      "session_usage_threshold": 85,
      "shrink_after_session_idle_minutes": 60
    },
    "server_group_id": "1c873056-9f4d-11ec-b909-0242ac120002",
    "single_expansion_count": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateOrUpdateScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
