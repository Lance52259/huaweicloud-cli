# UpdateBackupPolicyInfo

This API is used to modify the backup policy associated with the vault.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/backup/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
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
  --policy_id
    required    string    body    **Definition**
    Policy ID. This parameter is mandatory if backup protection is enabled. You can obtain the ID by calling the API for [Querying Information About the Backup Policy Bound to an HSS Vault](ShowBackupPolicyInfo.xml).
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --enabled
    optional    boolean    body    **Definition**
    Whether the policy is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: The policy is enabled.
    - **false**: The policy is disabled.
    **Default Value**
    true
  --operation_definition.day_backups
    optional    integer    body    **Definition**
    Number of daily backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --operation_definition.max_backups
    optional    integer    body    **Definition**
    Maximum number of backups that can be automatically created for an object. If the value is set to **-1**, backups will not be cleared when they reach the quantity limit. If this parameter and **retention_duration_days** are both left blank, the backups will be retained permanently.
    **Constraints**
    N/A
    **Range**
    The value can be -1 or in the range 1 to 99,999.
    **Default Value**
    -1
  --operation_definition.month_backups
    optional    integer    body    **Definition**
    Number of monthly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --operation_definition.retention_duration_days
    optional    integer    body    **Definition**
    Backup retention period, in days. The maximum value is 99,999. If the value is set to **-1**, backups will not be cleared by retention duration. If this parameter and **max_backups** are both left blank, the backups will be retained permanently.
    **Constraints**
    N/A
    **Range**
    Value range: -1 to 99,999
    **Default Value**
    -1
  --operation_definition.timezone
    optional    string    body    **Definition**
    Time zone where the user is located, for example, UTC+08:00
    **Constraints**
    This parameter cannot be set if none of the yearly, monthly, weekly, and daily backup parameters is selected.
    **Range**
    - UTC+05:00
    - UTC+06:00
    - UTC+07:00
    ...
    **Default Value**
    N/A
  --operation_definition.week_backups
    optional    integer    body    **Definition**
    Number of weekly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --operation_definition.year_backups
    optional    integer    body    **Definition**
    Number of yearly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --trigger.properties.pattern.[N]
    optional    array<string>    body    **Definition**
    Scheduling rule. This parameter is mandatory if the backup function is enabled with ransomware protection.
    **Constraints**
    A maximum of 24 rules can be configured.
    **Range**
    Scheduling rule. It complies with iCalendar RFC 2445, but it supports only parameters **FREQ**, **BYDAY**, **BYHOUR**, **BYMINUTE**, and **INTERVAL**. **FREQ** can be set only to **WEEKLY** or **DAILY**. *BYDAY** can be set to **MO**, **TU**, **WE**, **TH**, **FR**, **SA**, or **SU** (seven days of a week). **BYHOUR** ranges from 0 to 23 hours. **BYMINUTE** ranges from 0 minutes to 59 minutes. The scheduling interval must not be less than 1 hour. A maximum of 24 time points can be configured in a day. For example, if the scheduling time is 14:00 from Monday to Sunday, set the scheduling rule as follows: 'FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00' To start scheduling at 14:00 every day, the rule is as follows: FREQ=DAILY;INTERVAL=1;BYHOUR=14;BYMINUTE=00'
     **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS UpdateBackupPolicyInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateBackupPolicyInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enabled": true,
    "operation_definition": {
      "day_backups": 1,
      "max_backups": 1,
      "month_backups": 1,
      "retention_duration_days": 1,
      "timezone": "value",
      "week_backups": 1,
      "year_backups": 1
    },
    "policy_id": "value",
    "trigger": {
      "properties": {
        "pattern": [
          {}
        ]
      }
    }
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
hcloud HSS UpdateBackupPolicyInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
