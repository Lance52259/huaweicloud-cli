# SetRuleRestriction

Sets a control rule.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v1/{{project_id}}/app-center/app-rules/actions/set-rule-restriction`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_restrict_rule_switch
    required    boolean    body    Whether to enable application control. The options are **false** (disabled) and **true** (enabled).
  --app_control_mode
    optional    integer    body    Application control method. **0**: Prohibits applications in the list from running.
  --app_force_kill_proc_switch
    optional    boolean    body    Whether to force kill an application. The options are **false** (disabled) and **true** (enabled).
  --app_periodic_interval
    optional    integer    body    Interval for periodic monitoring, in minutes.
  --app_periodic_switch
    optional    boolean    body    Whether to enable periodic monitoring. The options are **false** (disabled) and **true** (enabled).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace SetRuleRestriction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SetRuleRestriction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_control_mode": 0,
    "app_force_kill_proc_switch": true,
    "app_periodic_interval": 5,
    "app_periodic_switch": false,
    "app_restrict_rule_switch": false
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace SetRuleRestriction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
