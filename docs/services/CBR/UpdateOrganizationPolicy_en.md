# UpdateOrganizationPolicy

This API is used to update an organization policy.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/organization-policies/{{organization_policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --organization_policy_id
    required    string    path    Organizational policy ID.
  --policy.description
    optional    string    body    Organization Policy Description
  --policy.effective_scope
    optional    string    body    Application scope of the organizational policy.
  --policy.name
    optional    string    body    Organization Policy Name
  --policy.policy_enabled
    optional    boolean    body    Whether the policy is enabled
  --policy.policy_name
    optional    string    body    Policy Name
  --policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.days_of_month.[N]
    optional    array<integer>    body    Sets specific days in each month to retain monthly backups. This parameter can only be set when **retention_type** is **Monthly**. The value can be any integer from **1** to **28**, or **-1**. Value **-1** indicates the last day of each month.
  --policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.days_of_week.[N]
    optional    array<string>    body    Sets specific days in each week to retain monthly backups. This parameter must be used together with **retention_weeks** and can only be set when **retention_type** is **Weekly**.
  --policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_duration_periods
    optional    integer    body    Sets the retention period of monthly backups, in the unit of months. The value can be any integer from **1** to **1200**, or **-1**. Value **-1** means that monthly retention rule is disabled.
  --policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_type
    optional    string    body    Monthly retention rule type.
  --policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_weeks.[N]
    optional    array<string>    body    Sets the weeks in each month to retain monthly backups. This parameter must be used together with **days_of_week** and can only be set when **retention_type** is **Weekly**.
  --policy.policy_operation_definition.advanced_retention_rules.weekly_retention_rules.days_of_week.[N]
    optional    array<string>    body    Sets specific days in each week to retain weekly backups.
  --policy.policy_operation_definition.advanced_retention_rules.weekly_retention_rules.retention_duration_periods
    optional    integer    body    Sets the retention period of weekly backups, in the unit of weeks. The value can be any integer from **1** to **5200**, or **-1**. Value **-1** means that weekly retention rule is disabled.
  --policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.days_of_month.[N]
    optional    array<integer>    body    Sets specific days for the selected months to retain yearly backups. This parameter can only be set when **retention_type** is **Monthly**. The value can be any integer from **1** to **28**, or **-1**. Value **-1** indicates the last day of each month. This parameter must be used together with **retention_months**.
  --policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.days_of_week.[N]
    optional    array<string>    body    Sets specific days in specific weeks of specific months to retain yearly backups. This parameter must be used together with **retention_weeks** and **retention_months** and can only be set when **retention_type** is **Weekly**.
  --policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_duration_periods
    optional    integer    body    Sets the retention period of yearly backups, in the unit of years. The value can be any integer from **1** to **100**, or **-1**. Value **-1** means that yearly retention rule is disabled.
  --policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_months.[N]
    optional    array<string>    body    Sets specific months to retain yearly backups. If **retention_type** is set to **Weekly**, this parameter must be set together with **retention_weeks** and **days_of_week**. If **retention_type** is set to **Monthly**, this parameter must be set together with **days_of_month**.
  --policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_type
    optional    string    body    Yearly retention rule type.
  --policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_weeks.[N]
    optional    array<string>    body    Sets the weeks in the selected months to retain yearly backups. This parameter must be used together with **retention_months** and **days_of_week** and can only be set when **retention_type** is **Weekly**.
  --policy.policy_operation_definition.cross_account_urn
    optional    string    body    The replication vault ID associated with the cross-account replication policy.
  --policy.policy_operation_definition.day_backups
    optional    integer    body    Specifies the number of retained daily backups. The latest backup of each day is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  --policy.policy_operation_definition.destination_project_id
    optional    string    body    ID of the replication destination project, which is mandatory for cross-region replication
  --policy.policy_operation_definition.destination_region
    optional    string    body    ID of the replication destination region, which is mandatory for cross-region replication. The value consists of 0 to 255 characters and can contain only letters, digits, underscores (_), and hyphens (-).
  --policy.policy_operation_definition.enable_acceleration
    optional    boolean    body    Whether to enable the acceleration function to shorten the replication time for cross-region replication. If this parameter is not set, the acceleration function is disabled.
  --policy.policy_operation_definition.full_backup_interval
    optional    integer    body    Defines how often (after how many incremental backups) a full backup is performed. If **-1** is specified, full backup will not be performed. 
     Minimum value: **-1** 
     Maximum value: **100**
  --policy.policy_operation_definition.max_backups
    optional    integer    body    Maximum number of retained backups. The value can be **-1** or ranges from **0** to **99999**. If the value is set to **-1**, the backups will not be cleared even though the configured retained backup quantity is exceeded. If this parameter and **retention_duration_days** are both left blank, the backups will be retained permanently.
  --policy.policy_operation_definition.month_backups
    optional    integer    body    Specifies the number of retained monthly backups. The latest backup of each month is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  --policy.policy_operation_definition.retention_duration_days
    optional    integer    body    Duration of retaining a backup, in days. The maximum value is **99999**. **-1** indicates that the backups will not be cleared based on the retention duration. If this parameter and **max_backups** are left blank at the same time, the backups will be retained permanently.
  --policy.policy_operation_definition.timezone
    optional    string    body    Time zone where the user is located, for example, UTC+08:00. Set this parameter only after you have configured any of the parameters **day_backups**, **week_backups**, **month_backups**, **year_backups**.
  --policy.policy_operation_definition.week_backups
    optional    integer    body    Specifies the number of retained weekly backups. The latest backup of each week is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  --policy.policy_operation_definition.year_backups
    optional    integer    body    Specifies the number of retained yearly backups. The latest backup of each year is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  --policy.policy_trigger.properties.pattern.[N]
    optional    array<string>    body    Scheduling rule. A maximum of 24 rules can be configured. The scheduling rule complies with iCalendar RFC 2445, but it supports only parameters **FREQ**, **BYDAY**, **BYHOUR**, **BYMINUTE**, and **INTERVAL**. **FREQ** can be set only to **WEEKLY** or **DAILY**. *BYDAY** can be set to **MO**, **TU**, **WE**, **TH**, **FR**, **SA**, or **SU** (seven days of a week). **BYHOUR** ranges from 0 to 23 hours. **BYMINUTE** ranges from 0 minutes to 59 minutes. The scheduling interval must not be less than 1 hour. A maximum of 24 time points are allowed in a day. For example, if the scheduling time is 14:00 (UTC time) from Monday to Sunday, set the scheduling rule as follows: **FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00**. For example, if the time of an area is UTC+8. The scheduling is performed at 14:00 every day in this area. The value of **FREQ** is the same as that of 14:00 minus 8. The rule is as follows: FREQ=DAILY;INTERVAL=1;BYHOUR=6;BYMINUTE=00.
  --policy.policy_trigger.properties.start_window_minutes
    optional    integer    body    Start window size. The value can be any integer from **60** to **480**, or **null**. Value **null** means that start window is disabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR UpdateOrganizationPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR UpdateOrganizationPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy": {
      "description": "string",
      "effective_scope": "string",
      "name": "string",
      "policy_enabled": true,
      "policy_name": "string",
      "policy_operation_definition": {
        "advanced_retention_rules": {
          "monthly_retention_rules": {
            "days_of_month": [
              {}
            ],
            "days_of_week": [
              {}
            ],
            "retention_duration_periods": 100,
            "retention_type": "WEEKLY",
            "retention_weeks": [
              {}
            ]
          },
          "weekly_retention_rules": {
            "days_of_week": [
              {}
            ],
            "retention_duration_periods": 100
          },
          "yearly_retention_rules": {
            "days_of_month": [
              {}
            ],
            "days_of_week": [
              {}
            ],
            "retention_duration_periods": 100,
            "retention_months": [
              {}
            ],
            "retention_type": "WEEKLY",
            "retention_weeks": [
              {}
            ]
          }
        },
        "cross_account_urn": "string",
        "day_backups": 0,
        "destination_project_id": "string",
        "destination_region": "string",
        "enable_acceleration": true,
        "full_backup_interval": 0,
        "max_backups": 0,
        "month_backups": 0,
        "retention_duration_days": 0,
        "timezone": "string",
        "week_backups": 0,
        "year_backups": 0
      },
      "policy_trigger": {
        "properties": {
          "pattern": [
            {}
          ],
          "start_window_minutes": 0
        }
      }
    }
  },
  "path": {
    "organization_policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR UpdateOrganizationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy.id
    string    Organization Policy ID
  policy.name
    string    Organization Policy Name
  policy.description
    string    Organization Policy Description
  policy.operation_type
    string    Organization policy type, which can be backup or replication.
  policy.domain_id
    string    Specifies the ID of the account to which the organization policy belongs.
  policy.policy_name
    string    Policy Name
  policy.policy_enabled
    boolean    Whether the policy is enabled
  policy.policy_operation_definition.day_backups
    integer    Specifies the number of retained daily backups. The latest backup of each day is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  policy.policy_operation_definition.destination_project_id
    string    ID of the replication destination project, which is mandatory for cross-region replication
  policy.policy_operation_definition.destination_region
    string    ID of the replication destination region, which is mandatory for cross-region replication. The value consists of 0 to 255 characters and can contain only letters, digits, underscores (_), and hyphens (-).
  policy.policy_operation_definition.enable_acceleration
    boolean    Whether to enable the acceleration function to shorten the replication time for cross-region replication. If this parameter is not set, the acceleration function is disabled.
  policy.policy_operation_definition.max_backups
    integer    Maximum number of retained backups. The value can be **-1** or ranges from **0** to **99999**. If the value is set to **-1**, the backups will not be cleared even though the configured retained backup quantity is exceeded. If this parameter and **retention_duration_days** are both left blank, the backups will be retained permanently.
  policy.policy_operation_definition.month_backups
    integer    Specifies the number of retained monthly backups. The latest backup of each month is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  policy.policy_operation_definition.retention_duration_days
    integer    Duration of retaining a backup, in days. The maximum value is **99999**. **-1** indicates that the backups will not be cleared based on the retention duration. If this parameter and **max_backups** are left blank at the same time, the backups will be retained permanently.
  policy.policy_operation_definition.timezone
    string    Time zone where the user is located, for example, UTC+08:00. Set this parameter only after you have configured any of the parameters **day_backups**, **week_backups**, **month_backups**, **year_backups**.
  policy.policy_operation_definition.week_backups
    integer    Specifies the number of retained weekly backups. The latest backup of each week is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  policy.policy_operation_definition.year_backups
    integer    Specifies the number of retained yearly backups. The latest backup of each year is saved in the long term. This parameter can be effective together with the maximum number of retained backups specified by **max_backups**. The value ranges from 0 to 100. If this parameter is configured, **timezone** is mandatory.
  policy.policy_operation_definition.full_backup_interval
    integer    Defines how often (after how many incremental backups) a full backup is performed. If **-1** is specified, full backup will not be performed. 
     Minimum value: **-1** 
     Maximum value: **100**
  policy.policy_operation_definition.cross_account_urn
    string    The replication vault ID associated with the cross-account replication policy.
  policy.policy_operation_definition.advanced_retention_rules.weekly_retention_rules.days_of_week.[N]
    array<string>    Sets specific days in each week to retain weekly backups.
  policy.policy_operation_definition.advanced_retention_rules.weekly_retention_rules.retention_duration_periods
    integer    Sets the retention period of weekly backups, in the unit of weeks. The value can be any integer from **1** to **5200**, or **-1**. Value **-1** means that weekly retention rule is disabled.
  policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_type
    string    Monthly retention rule type.
  policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_weeks.[N]
    array<string>    Sets the weeks in each month to retain monthly backups. This parameter must be used together with **days_of_week** and can only be set when **retention_type** is **Weekly**.
  policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.days_of_week.[N]
    array<string>    Sets specific days in each week to retain monthly backups. This parameter must be used together with **retention_weeks** and can only be set when **retention_type** is **Weekly**.
  policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.days_of_month.[N]
    array<integer>    Sets specific days in each month to retain monthly backups. This parameter can only be set when **retention_type** is **Monthly**. The value can be any integer from **1** to **28**, or **-1**. Value **-1** indicates the last day of each month.
  policy.policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_duration_periods
    integer    Sets the retention period of monthly backups, in the unit of months. The value can be any integer from **1** to **1200**, or **-1**. Value **-1** means that monthly retention rule is disabled.
  policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_type
    string    Yearly retention rule type.
  policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_months.[N]
    array<string>    Sets specific months to retain yearly backups. If **retention_type** is set to **Weekly**, this parameter must be set together with **retention_weeks** and **days_of_week**. If **retention_type** is set to **Monthly**, this parameter must be set together with **days_of_month**.
  policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_weeks.[N]
    array<string>    Sets the weeks in the selected months to retain yearly backups. This parameter must be used together with **retention_months** and **days_of_week** and can only be set when **retention_type** is **Weekly**.
  policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.days_of_month.[N]
    array<integer>    Sets specific days for the selected months to retain yearly backups. This parameter can only be set when **retention_type** is **Monthly**. The value can be any integer from **1** to **28**, or **-1**. Value **-1** indicates the last day of each month. This parameter must be used together with **retention_months**.
  policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.days_of_week.[N]
    array<string>    Sets specific days in specific weeks of specific months to retain yearly backups. This parameter must be used together with **retention_weeks** and **retention_months** and can only be set when **retention_type** is **Weekly**.
  policy.policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_duration_periods
    integer    Sets the retention period of yearly backups, in the unit of years. The value can be any integer from **1** to **100**, or **-1**. Value **-1** means that yearly retention rule is disabled.
  policy.policy_trigger.properties.pattern.[N]
    array<string>    Scheduling rule of the scheduler. A maximum of 24 rules can be configured. The scheduling rule complies with iCalendar RFC 2445, but it supports only the **FREQ**, **BYDAY**, **BYHOUR**, **BYMINUTE**, and **INTERVAL** parameters. **FREQ** can be set only to **WEEKLY** or **DAILY**. **BYDAY** can be set to **MO**, **TU**, **WE**, **TH**, **FR**, **SA**, and **SU** (seven days of a week). **BYHOUR** ranges from 0 to 23 hours. **BYMINUTE** ranges from 0 to 59 minutes. The scheduling interval cannot be less than 1 hour. A maximum of 24 time points are allowed in a day. For example, if the scheduling time is 14:00 (UTC) from Monday to Sunday, set the scheduling rule as follows: **FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00**. If the scheduling time is 14:00 (UTC+8) every day, set the scheduling rule as follows: **FREQ=DAILY;INTERVAL=1;BYHOUR=6;BYMINUTE=00**
  policy.policy_trigger.properties.start_window_minutes
    integer    Start window size.
  policy.status
    string    Organization Policy Status
  policy.domain_name
    string    Account to which the organizational policy belongs.
  policy.effective_scope
    string    Application scope of the organizational policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "description": "",
    "domain_id": "0ae13f008700d53f0fb4c01200e79660",
    "id": "5f5dd325-d7d1-4693-9d97-db37ecb91696",
    "name": "organization-policies_update_test",
    "operation_type": "backup",
    "policy_enabled": false,
    "policy_name": "policy_update_test",
    "policy_operation_definition": {
      "day_backups": 0,
      "full_backup_interval": -1,
      "max_backups": -1,
      "month_backups": 0,
      "retention_duration_days": 30,
      "timezone": "UTC+08:00",
      "week_backups": 0,
      "year_backups": 0
    },
    "policy_trigger": {
      "properties": {
        "pattern": [
          "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00"
        ]
      }
    },
    "status": "syncing"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
