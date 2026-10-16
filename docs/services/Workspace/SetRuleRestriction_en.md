# SetRuleRestriction

Sets a control rule.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v1/{{project_id}}/app-center/app-rules/actions/set-rule-restriction`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace SetRuleRestriction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SetRuleRestriction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_control_mode": 1,
    "app_force_kill_proc_switch": true,
    "app_periodic_interval": 1,
    "app_periodic_switch": true,
    "app_restrict_rule_switch": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace SetRuleRestriction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
