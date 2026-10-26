# ListBackupPolicy

This API is used to query the backup policy list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/backup/policies`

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
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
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
    optional    string    query    **Definition**
    Protection policy ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].enabled
    boolean    **Definition**
    Whether the policy is enabled.
    **Range**
    - **true**: The policy is enabled.
    - **false**: The policy is disabled.
  data_list.[N].id
    string    **Definition**
    Policy ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].name
    string    **Definition**
    Policy name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].operation_type
    string    **Definition**
    Backup type.
    **Range**
    - **backup**
  data_list.[N].operation_definition.day_backups
    integer    **Definition**
    Number of daily backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Range**
    The value range is 0 to 100.
  data_list.[N].operation_definition.max_backups
    integer    **Definition**
    Maximum number of backups that can be automatically created for a backup object. If the value is set to **-1**, backups will not be cleared when they reach the quantity limit. If this parameter and **retention_duration_days** are both left blank, the backups will be retained permanently.
    **Range**
    The value can be -1 or in the range 1 to 99,999.
  data_list.[N].operation_definition.month_backups
    integer    **Definition**
    Number of monthly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Range**
    The value range is 0 to 100.
  data_list.[N].operation_definition.retention_duration_days
    integer    **Definition**
    Backup retention period, in days. The maximum value is 99,999. If the value is set to **-1**, backups will not be cleared by retention duration. If this parameter and **max_backups** are both left blank, the backups will be retained permanently.
    **Range**
    Minimum value: -1; maximum value: 99,999
  data_list.[N].operation_definition.timezone
    string    **Definition**
    Time zone where the user is located, for example, UTC+08:00
    **Constraints**
    This parameter cannot be set if none of the yearly, monthly, weekly, and daily backup parameters is selected.
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  data_list.[N].operation_definition.week_backups
    integer    **Definition**
    Number of weekly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Range**
    - UTC+05:00
    - UTC+06:00
    - UTC+07:00
    ...
  data_list.[N].operation_definition.year_backups
    integer    **Definition**
    Number of yearly backups retained, which is not affected by the allowed maximum number of retained backups. If this parameter is configured, **timezone** is mandatory.
    **Range**
    The value range is 0 to 100.
  data_list.[N].trigger.id
    string    **Definition**
    Scheduler ID
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].trigger.name
    string    **Definition**
    Scheduler name
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].trigger.type
    string    **Definition**
    Scheduler type. Currently, only **time** is supported.
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].trigger.properties.pattern.[N]
    array<string>    **Definition**
    Scheduling policy of the scheduler.
    **Range**
    The value contains a maximum of 10,240 characters and complies with iCalendar RFC 2445. However, only FREQ, BYDAY, BYHOUR, and BYMINUTE are supported. FREQ can be set to only WEEKLY or DAILY. BYDAY can be set to the seven days in a week (MO, TU, WE, TH, FR, SA and SU). BYHOUR can be set to 0 to 23 hours. BYMINUTE can be set to 0 to 59 minutes. The interval between time points cannot be less than one hour. Multiple backup time points can be set in a backup policy, and up to 24 time points can be set for a day.
  data_list.[N].trigger.properties.start_time
    string    **Definition**
    Scheduler start time. Example: 2020-01-08 09:59:49
    **Range**
    The value contains 0 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "enabled": true,
      "id": "id111",
      "operation_definition": {
        "day_backups": 10,
        "max_backups": 100
      },
      "trigger": {
        "id": "schdule_id",
        "name": "schdule",
        "properties": {
          "pattern": [
            "FREQ=DAILY;BYHOUR=16;BYMINUTE=00"
          ],
          "start_time": "2020-01-08 09:59:49"
        }
      }
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
