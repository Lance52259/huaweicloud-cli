# ShowRuleRestriction

Queries control rules.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/app-rules/actions/get-rule-restriction`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ShowRuleRestriction --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_restrict_rule_switch
    boolean    Whether to enable application control. The options are **false** (disabled) and **true** (enabled).
  app_control_mode
    integer    Application control method. **0**: Prohibits applications in the list from running.
  app_periodic_switch
    boolean    Whether to enable periodic monitoring. The options are **false** (disabled) and **true** (enabled).
  app_periodic_interval
    integer    Interval for periodic monitoring, in minutes.
  app_force_kill_proc_switch
    boolean    Whether to force kill an application. The options are **false** (disabled) and **true** (enabled).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_control_mode": 0,
  "app_force_kill_proc_switch": true,
  "app_periodic_interval": 5,
  "app_periodic_switch": false,
  "app_restrict_rule_switch": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
