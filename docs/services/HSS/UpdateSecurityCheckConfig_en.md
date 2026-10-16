# UpdateSecurityCheckConfig

This API is used to modify the scheduled configuration of a security check.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/security-check/config`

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
  --check_period_type
    optional    string    body    Health check period type. The options are day and week.
  --content.[N]
    optional    array<string>    body    Health check content. The value can be **asset**, **vul**, **baseline**, or **event**.
  --day_period
    optional    integer    body    Period by day
  --host_id_list.[N]
    optional    array<string>    body    Selected Server IDs
  --hour
    optional    integer    body    Health check duration: hour
  --operate_all
    optional    boolean    body    Indicates whether to select all servers. Selecting all servers is irrelevant to the search criteria.
  --status
    optional    boolean    body    Health check status, whether to enable the chack
  --task_id
    optional    integer    body    Scheduled task ID, which is saved but not displayed on the GUI.
  --week_period.[N]
    optional    array<string>    body    Weekly period. The selected date is added to this list. The options are mon, tue, wed, thu, fri, sat, and sun.
```

## Examples

1. Run `hcloud HSS UpdateSecurityCheckConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateSecurityCheckConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "check_period_type": "value",
    "content": [
      {}
    ],
    "day_period": 1,
    "host_id_list": [
      {}
    ],
    "hour": 1,
    "operate_all": true,
    "status": true,
    "task_id": 1,
    "week_period": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateSecurityCheckConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
