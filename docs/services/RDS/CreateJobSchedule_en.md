# CreateJobSchedule

Creating a Scheduled Database Task Policy

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/db-job/schedules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --schedule_type
    required    string    body    Policy type. The value can be snapshot or sync.
  --daily_frequency.active_end_time
    optional    string    body    Last execution time, in the format of HH:mm:ss. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --daily_frequency.active_start_time
    optional    string    body    Time of the first execution on each day. If freq_subday_type is set to once, the task is executed only once a day. The value is in HH:mm:ss format.
  --daily_frequency.freq_interval_unit
    optional    string    body    Execution interval unit. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --daily_frequency.freq_subday_interval
    optional    integer    body    Execution interval. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --daily_frequency.freq_subday_type
    optional    string    body    Daily frequency type.
  --duration.active_end_date
    optional    string    body    Last execution date, in the format of yyyy-MM-dd. By default, the execution does not end.
  --duration.active_start_date
    optional    string    body    First execution date, in the format of yyyy-MM-dd.
  --frequency.freq_interval
    optional    integer    body    Execution interval.
  --frequency.freq_interval_day_monthly
    optional    integer    body    Monthly execution dates. This parameter is mandatory when freq_type is set to monthly_day.
    If freq_type is not set to monthly_day, this parameter does not take effect.
  --frequency.freq_interval_monthly
    optional    string    body    Days in a week when the task is executed in the current month. This parameter is mandatory when freq_type is set to monthly_week.
    If freq_type is not set to monthly_week, this parameter does not take effect.
  --frequency.freq_interval_weekly.[N]
    optional    array<string>    body    Days in a week when the task is executed. This parameter is mandatory when freq_type is set to weekly.
    If freq_type is not set to weekly, this parameter does not take effect.
  --frequency.freq_relative_interval_monthly
    optional    string    body    Week in a month when the task is executed. This parameter is mandatory when freq_type is set to monthly_week.
    If freq_type is not set to monthly_week, this parameter does not take effect.
  --frequency.freq_type
    optional    string    body    Frequency type of the schedule.
  --job_schedule_type
    optional    string    body    Plan type. The default value is recurring.
    
    automatically: The plan is automatically started when the SQL Server Agent is started.
    cpu_idle: The plan is started when the CPU is idle.
    recurring: The plan is executed repeatedly.
    one_time: The plan is executed once.
  --one_time_occurrence.active_start_date
    optional    string    body    Execution date, in the format of yyyy-MM-dd.
  --one_time_occurrence.active_start_time
    optional    string    body    Execution time, in the format of HH:mm:ss.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateJobSchedule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateJobSchedule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    "job_schedule_type": "value",
    "one_time_occurrence": {
      "active_start_date": "2023-01-01",
      "active_start_time": "01:00:59"
    },
    "schedule_type": "sync"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS CreateJobSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01"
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
