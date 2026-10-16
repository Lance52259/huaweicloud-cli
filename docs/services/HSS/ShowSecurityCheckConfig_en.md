# ShowSecurityCheckConfig

This API is used to query the scheduled configuration of a security check.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/security-check/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowSecurityCheckConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Scheduled task ID, which is saved but not displayed on the GUI.
  status
    boolean    Health check status, whether to enable the check
  check_period_type
    string    Health check period type. The options are day and week.
  day_period
    integer    Period by day
  week_period.[N]
    array<string>    Weekly period. The selected date is added to this list. The options are mon, tue, wed, thu, fri, sat, and sun.
  hour
    integer    Health check duration: hour
  content.[N]
    array<string>    Health check content. The value can be **asset**, **vul**, **baseline**, or **event**.
  host_id_list.[N]
    array<string>    Selected Server IDs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_period_type": "day",
  "content": [
    "asset",
    "vul",
    "baseline",
    "event"
  ],
  "day_period": 1,
  "host_id_list": [
    "xxx"
  ],
  "hour": 1,
  "status": true,
  "task_id": 11,
  "week_period": [
    "mon"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
