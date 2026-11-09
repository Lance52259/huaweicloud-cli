# StartProtection

This API is used to enable ransomware prevention. Ensure that the region has Cloud Backup and Recovery (CBR), because ransomware prevention depends on it.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/ransomware/protection/open`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --agent_id_list.[N]
    required    array<string>    body    **Definition**
    IDs of agents where protection is enabled.
    **Constraints**
    N/A
    **Range**
    The list can contain 0 to 64 items.
    **Default Value**
    N/A
  --backup_protection_status
    required    string    body    **Definition**
    Whether server backup is enabled. If server backup is enabled, **backup_cycle** is mandatory.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **closed**
      - **opened**
    **Default Value**
    N/A
  --host_id_list.[N]
    required    array<string>    body    **Definition**
    IDs of servers where protection is enabled.
    **Constraints**
    N/A
    **Range**
    The list can contain 0 to 64 items.
    **Default Value**
    N/A
  --operating_system
    required    string    body    **Definition**
    OS supported by the policy.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **Windows**
      - **Linux**
    **Default Value**
    N/A
  --ransom_protection_status
    required    string    body    **Definition**
    Whether ransomware prevention is enabled. If ransomware prevention is enabled, specify either **protection_policy_id** or **create_protection_policy**.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **closed**
      - **opened**
    **Default Value**
    N/A
  --backup_cycle.enabled
    optional    boolean    body    **Definition**
    Whether the policy is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: The policy is enabled.
    - **false**: The policy is disabled.
    **Default Value**
    true
  --backup_cycle.operation_definition.day_backups
    optional    integer    body    **Definition**
    Number of daily backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --backup_cycle.operation_definition.max_backups
    optional    integer    body    **Definition**
    Maximum number of backups that can be automatically created for an object. If the value is set to **-1**, backups will not be cleared when they reach the quantity limit. If this parameter and **retention_duration_days** are both left blank, the backups will be retained permanently.
    **Constraints**
    N/A
    **Range**
    The value can be -1 or in the range 1 to 99,999.
    **Default Value**
    -1
  --backup_cycle.operation_definition.month_backups
    optional    integer    body    **Definition**
    Number of monthly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --backup_cycle.operation_definition.retention_duration_days
    optional    integer    body    **Definition**
    Backup retention period, in days. The maximum value is 99,999. If the value is set to **-1**, backups will not be cleared by retention duration. If this parameter and **max_backups** are both left blank, the backups will be retained permanently.
    **Constraints**
    N/A
    **Range**
    Value range: -1 to 99,999
    **Default Value**
    -1
  --backup_cycle.operation_definition.timezone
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
  --backup_cycle.operation_definition.week_backups
    optional    integer    body    **Definition**
    Number of weekly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --backup_cycle.operation_definition.year_backups
    optional    integer    body    **Definition**
    Number of yearly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 100.
    **Default Value**
    N/A
  --backup_cycle.policy_id
    optional    string    body    **Definition**
    Policy ID. This parameter is mandatory if backup protection is enabled.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --backup_cycle.trigger.properties.pattern.[N]
    optional    array<string>    body    **Definition**
    Scheduling rule. This parameter is mandatory if the backup function is enabled with ransomware protection.
    **Constraints**
    A maximum of 24 rules can be configured.
    **Range**
    Scheduling rule. It complies with iCalendar RFC 2445, but it supports only parameters **FREQ**, **BYDAY**, **BYHOUR**, **BYMINUTE**, and **INTERVAL**. **FREQ** can be set only to **WEEKLY** or **DAILY**. *BYDAY** can be set to **MO**, **TU**, **WE**, **TH**, **FR**, **SA**, or **SU** (seven days of a week). **BYHOUR** ranges from 0 to 23 hours. **BYMINUTE** ranges from 0 minutes to 59 minutes. The scheduling interval must not be less than 1 hour. A maximum of 24 time points can be configured in a day. For example, if the scheduling time is 14:00 from Monday to Sunday, set the scheduling rule as follows: 'FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00' To start scheduling at 14:00 every day, the rule is as follows: FREQ=DAILY;INTERVAL=1;BYHOUR=14;BYMINUTE=00'
     **Default Value**
    N/A
  --backup_policy_id
    optional    string    body    **Definition**
    Backup policy ID.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters.
    **Default Value**
    N/A
  --backup_resources.resource_list.[N].history_backup_status
    optional    string    body    **Definition**
    Whether to enable backup status depends on **error_message** or **status** of available servers. If **error_message** is left blank, backup is not enabled and the value of this field is **closed**. If **error_message** has a value, the value of this field is **opened**.
    **Constraints**
    N/A
    **Range**
    - **closed**: Backup is disabled.
    - **opened**: Backup is enabled.
    **Default Value**
    N/A
  --backup_resources.resource_list.[N].host_id
    optional    string    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --backup_resources.vault_id
    optional    string    body    **Definition**
    Select the ID of the vault to be bound. The value cannot be empty.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 64 characters.
    **Default Value**
    N/A
  --create_protection_policy.bait_protection_status
    optional    string    body    **Definition**
    Whether to enable honeypot protection. This parameter is mandatory when you create a protection policy.
    **Constraints**
    N/A
    **Range**
    The option is as follows:
      - **opened**
    **Default Value**
    N/A
  --create_protection_policy.exclude_directory
    optional    string    body    **Definition**
    (Optional) Excluded directory.
    **Constraints**
    Separate multiple directories with semicolons (;). You can configure up to 20 excluded directories.
    **Range**
    The value can contain 0 to 128 characters. Only the following special characters are allowed: ._+-. The value cannot start with a space. Up to 256 characters are allowed.
    **Default Value**
    N/A
  --create_protection_policy.operating_system
    optional    string    body    **Definition**
    OS that supports the policy. This parameter is mandatory when you create a protection policy.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
      - **Windows**
      - **Linux**
    **Default Value**
    N/A
  --create_protection_policy.policy_id
    optional    string    body    **Definition**
    Policy ID. This parameter is optional for a new policy.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters.
    **Default Value**
    N/A
  --create_protection_policy.policy_name
    optional    string    body    **Definition**
    Policy name. This parameter is mandatory when you create a protection policy.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters.
    **Default Value**
    N/A
  --create_protection_policy.process_whitelist.[N].hash
    optional    string    body    **Definition**
    Process hash.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --create_protection_policy.process_whitelist.[N].path
    optional    string    body    **Definition**
    Process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --create_protection_policy.protection_directory
    optional    string    body    **Definition**
    Protected directory. This parameter is mandatory when you create a protection policy.
    **Constraints**
    Separate multiple directories with semicolons (;). You can configure up to 20 directories.
    **Range**
    The value can contain 0 to 128 characters. Only the following special characters are allowed: ._+-. The value cannot start with a space. Up to 256 characters are allowed.
    **Default Value**
    N/A
  --create_protection_policy.protection_mode
    optional    string    body    **Definition**
    Protection action. This parameter is mandatory when you create a protection policy.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **alarm_and_isolation**: Report an alarm and isolate
      - **alarm_only**: Only report an alarm
    **Default Value**
    N/A
  --create_protection_policy.protection_type
    optional    string    body    **Definition**
    Type of the file to be protected. This parameter is mandatory when you create a protection policy.
    **Constraints**
    N/A
    **Range**
    txt, csv, rtf, doc, docx, xls, xlsx, ppt, pptx, pdf, xml, json, sql, mdf, dbf, ldf, db, myd, wdb, si, cfs, cfe, fnm, fdx, fdt, tvx, tvf, tvd, tim, nvd, nvm, dvd, dvm, jpeg, bmp, gif, png, tiff, eps, mp3, mp4, avi, mpg, wmv, RMVB, mov, 3pg, swf, flv, rar, gz, tgz, zip, 7z, cpp, c, java, asp, php, python, html, js, vdi, vmdk, vdx, ovf, qcow2, vmem, vswp, img, bak, back, cer, crt, pem, key, csr
    **Default Value**
    N/A
  --create_protection_policy.runtime_detection_status
    optional    string    body    **Definition**
    Whether to perform runtime checks.
    **Constraints**
    N/A
    **Range**
    Currently, it can only be disabled. This field is reserved.
      - **closed**
    **Default Value**
    N/A
  --protection_policy_id
    optional    string    body    **Definition**
    Ransomware prevention policy ID. This parameter is mandatory if you select an existing protection policy when enabling ransomware protection.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS StartProtection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS StartProtection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "backup_cycle": {
      "enabled": true,
      "operation_definition": {
        "day_backups": 0,
        "max_backups": 1,
        "month_backups": 1,
        "retention_duration_days": 0,
        "timezone": "string",
        "week_backups": 0,
        "year_backups": 0
      },
      "policy_id": "f75b333f-f42c-4ea4-b990-5e9be129797f",
      "trigger": {
        "properties": {
          "pattern": [
            {}
          ]
        }
      }
    },
    "backup_policy_id": "string",
    "backup_protection_status": "string",
    "backup_resources": {
      "resource_list": [
        {
          "history_backup_status": "opened",
          "host_id": "string"
        }
      ],
      "vault_id": "string"
    },
    "create_protection_policy": {
      "bait_protection_status": "string",
      "exclude_directory": "string",
      "operating_system": "string",
      "policy_id": "string",
      "policy_name": "policy_name",
      "process_whitelist": [
        {
          "hash": "string",
          "path": "string"
        }
      ],
      "protection_directory": "protection_directory",
      "protection_mode": "string",
      "protection_type": "protection_type",
      "runtime_detection_status": "string"
    },
    "host_id_list": [
      {}
    ],
    "operating_system": "string",
    "protection_policy_id": "string",
    "ransom_protection_status": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS StartProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
