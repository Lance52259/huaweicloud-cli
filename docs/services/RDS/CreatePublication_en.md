# CreatePublication

Create Release

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/replication/publications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --is_create_snapshot_immediately
    required    boolean    body    Whether to create a snapshot immediately.
  --job_schedule.id
    required    string    body    Schedule ID.
  --publication_database
    required    string    body    Release the database name.
  --publication_name
    required    string    body    Release name.
    The release name length can range from 5 to 64 characters and must consist of letters, numbers, or underscores. It cannot contain other special characters.
  --tables.[N].table_name
    required    string    body    Table name.
  --extend_tables.[N]
    optional    array<string>    body    Select all tables that need to be removed after selecting all tables.
  --is_select_all_table
    optional    boolean    body    Whether to select all data tables.
  --job_schedule.daily_frequency.active_end_time
    optional    string    body    Last execution time, in the format of HH:mm:ss. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --job_schedule.daily_frequency.active_start_time
    optional    string    body    Time of the first execution on each day. If freq_subday_type is set to once, the task is executed only once a day. The value is in HH:mm:ss format.
  --job_schedule.daily_frequency.freq_interval_unit
    optional    string    body    Execution interval unit. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --job_schedule.daily_frequency.freq_subday_interval
    optional    integer    body    Execution interval. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --job_schedule.daily_frequency.freq_subday_type
    optional    string    body    Daily frequency type.
  --job_schedule.duration.active_end_date
    optional    string    body    Last execution date, in the format of yyyy-MM-dd. By default, the execution does not end.
  --job_schedule.duration.active_start_date
    optional    string    body    First execution date, in the format of yyyy-MM-dd.
  --job_schedule.frequency.freq_interval
    optional    integer    body    Execution interval.
  --job_schedule.frequency.freq_interval_day_monthly
    optional    integer    body    Monthly execution dates. This parameter is mandatory when freq_type is set to monthly_day.
    If freq_type is not set to monthly_day, this parameter does not take effect.
  --job_schedule.frequency.freq_interval_monthly
    optional    string    body    Days in a week when the task is executed in the current month. This parameter is mandatory when freq_type is set to monthly_week.
    If freq_type is not set to monthly_week, this parameter does not take effect.
  --job_schedule.frequency.freq_interval_weekly.[N]
    optional    array<string>    body    Days in a week when the task is executed. This parameter is mandatory when freq_type is set to weekly.
    If freq_type is not set to weekly, this parameter does not take effect.
  --job_schedule.frequency.freq_relative_interval_monthly
    optional    string    body    Week in a month when the task is executed. This parameter is mandatory when freq_type is set to monthly_week.
    If freq_type is not set to monthly_week, this parameter does not take effect.
  --job_schedule.frequency.freq_type
    optional    string    body    Frequency type of the schedule.
  --job_schedule.job_schedule_type
    optional    string    body    Schedule type.
    
    automatically：The task starts when the SQL Server Agent is started.
    cpu_idle：The task starts when the CPU is idle.
    recurring：The task is executed repeatedly.
    one_time：The task is executed only once.
  --job_schedule.one_time_occurrence.active_start_date
    optional    string    body    Execution date, in the format of yyyy-MM-dd.
  --job_schedule.one_time_occurrence.active_start_time
    optional    string    body    Execution time, in the format of HH:mm:ss.
  --subscription_options.allow_initialize_from_backup
    optional    boolean    body    Whether backup files can be used for initialization.
    
    true：Backup files can be used for initialization.
    false：Backup files cannot be used for initialization.
  --subscription_options.independent_agent
    optional    boolean    body    Whether an independent distribution agent is used.
    
    true：An agent is used.
    false：No agent is used.
  --subscription_options.replicate_ddl
    optional    boolean    body    Whether schema changes can be replicated.
    
    true：Schema changes can be replicated.
    false：Schema changes cannot be replicated.
  --subscription_options.snapshot_always_available
    optional    boolean    body    Whether snapshots are always available. Independent Distribution Agent must be enabled.
    
    true：Snapshots are always available.
    false：Snapshots are not always available.
  --tables.[N].article_properties.delete_delivery_format
    optional    string    body    DELETE delivery format.
  --tables.[N].article_properties.delete_stored_procedure
    optional    string    body    DELETE stored procedure. This parameter is mandatory when delete_delivery_format is set to call_procedure or xcall_procedure.
  --tables.[N].article_properties.destination_object_name
    optional    string    body    Name of the target object.
  --tables.[N].article_properties.destination_object_owner
    optional    string    body    Namespace of the target object.
  --tables.[N].article_properties.insert_delivery_format
    optional    string    body    INSERT delivery format.
  --tables.[N].article_properties.insert_stored_procedure
    optional    string    body    INSERT stored procedure. This parameter is mandatory when insert_delivery_format is set to call_procedure.
  --tables.[N].article_properties.update_delivery_format
    optional    string    body    UPDATE delivery format.
  --tables.[N].article_properties.update_stored_procedure
    optional    string    body    UPDATE stored procedure. This parameter is mandatory when update_delivery_format is set to call_procedure, mcall_procedure, xcall_procedure, or scall_procedure.
  --tables.[N].columns.[N]
    optional    array<string>    body    Published fields. If this parameter is null or is left empty, all fields are selected.
  --tables.[N].filter.column
    optional    string    body    Filter field. This parameter is valid only when the filter relationship is empty. If the filter relationship is empty, this parameter is mandatory.
  --tables.[N].filter.condition
    optional    string    body    Filter condition. This parameter is valid only when the filter relationship is empty. If the filter relationship is empty, this parameter is mandatory.
  --tables.[N].filter.filters.[N].column
    optional    string    body    Filter field. This parameter is valid only when the filter relationship is empty. If the filter relationship is empty, this parameter is mandatory.
  --tables.[N].filter.filters.[N].condition
    optional    string    body    Filter condition. This parameter is valid only when the filter relationship is empty. If the filter relationship is empty, this parameter is mandatory.
  --tables.[N].filter.filters.[N].filters.[N]
    optional    array<object>    body    Lower-level filter. This parameter is valid only when the filter relationship is not empty. If the filter relationship is not empty, this parameter is mandatory.
  --tables.[N].filter.filters.[N].relation
    optional    string    body    Filter relationship. If the value is empty, the current filter is the lowest-level filter.
    If the value is not empty, there are lower-level filters.
  --tables.[N].filter.filters.[N].value
    optional    string    body    Filter value. This parameter is valid only when the filter relationship is empty. If the filter relationship is empty, this parameter is mandatory.
  --tables.[N].filter.relation
    optional    string    body    Filter relationship. If the value is empty, the current filter is the lowest-level filter.
    If the value is not empty, there are lower-level filters.
  --tables.[N].filter.value
    optional    string    body    Filter value. This parameter is valid only when the filter relationship is empty. If the filter relationship is empty, this parameter is mandatory.
  --tables.[N].filter_statement
    optional    string    body    Filter statement. The value cannot contain single quotation marks (').
  --tables.[N].primary_key.[N]
    optional    array<string>    body    Primary key.
  --tables.[N].schema
    optional    string    body    Namespace.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreatePublication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreatePublication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extend_tables": [
      {}
    ],
    "is_create_snapshot_immediately": true,
    "is_select_all_table": true,
    "job_schedule": {
      "daily_frequency": {
        "active_end_time": "23:59:59",
        "active_start_time": "01:00:59",
        "freq_interval_unit": "minute",
        "freq_subday_interval": "10",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "2023-01-01"
      },
      "frequency": {
        "freq_interval": "5",
        "freq_interval_day_monthly": "31",
        "freq_interval_monthly": "weekday",
        "freq_interval_weekly": [
          {}
        ],
        "freq_relative_interval_monthly": "fourth",
        "freq_type": "daily"
      },
      "id": "7be09cc4-c269-4f3a-9539-aaf2b40d79a0",
      "job_schedule_type": "value",
      "one_time_occurrence": {
        "active_start_date": "2023-01-01",
        "active_start_time": "01:00:59"
      }
    },
    "publication_database": "DATABASE_NAME",
    "publication_name": "publication_name",
    "subscription_options": {
      "allow_initialize_from_backup": true,
      "independent_agent": true,
      "replicate_ddl": true,
      "snapshot_always_available": true
    },
    "tables": [
      {
        "article_properties": {
          "delete_delivery_format": "value",
          "delete_stored_procedure": "value",
          "destination_object_name": "DESTINATION_TABLE_TEST_1",
          "destination_object_owner": "dbo",
          "insert_delivery_format": "value",
          "insert_stored_procedure": "value",
          "update_delivery_format": "value",
          "update_stored_procedure": "value"
        },
        "columns": [
          {}
        ],
        "filter": {
          "column": "ID",
          "condition": "\u003e",
          "filters": [
            {
              "column": "ID",
              "condition": "\u003e",
              "filters": [
                {}
              ],
              "relation": "and",
              "value": "1"
            }
          ],
          "relation": "and",
          "value": "1"
        },
        "filter_statement": "WHERE [ID] \u003e 1",
        "primary_key": [
          {}
        ],
        "schema": "dbo",
        "table_name": "TABLE_TEST_1"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS CreatePublication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "7be09cc4-c269-4f3a-9539-aaf2b40d79a0"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
