# BatchModifySubscription

This API is used to modify subscriptions in batches for a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --subscription_ids.[N]
    required    array<string>    body    IDs of subscriptions to modify. The subscriptions to modify must belong to the same instance.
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
  --job_schedule.id
    optional    string    body    Schedule ID.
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
  --job_schedule.schedule_type
    optional    string    body    Strategy Type.
  --job_schedule.user_defined
    optional    boolean    body    Custom Policy or Not.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS BatchModifySubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS BatchModifySubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_schedule": {
      "daily_frequency": {
        "active_end_time": "value",
        "active_start_time": "value",
        "freq_interval_unit": "value",
        "freq_subday_interval": 1,
        "freq_subday_type": "value"
      },
      "duration": {
        "active_end_date": "value",
        "active_start_date": "value"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_day_monthly": 1,
        "freq_interval_monthly": "value",
        "freq_interval_weekly": [
          {}
        ],
        "freq_relative_interval_monthly": "value",
        "freq_type": "value"
      },
      "id": "value",
      "job_schedule_type": "value",
      "one_time_occurrence": {
        "active_start_date": "value",
        "active_start_time": "value"
      },
      "schedule_type": "value",
      "user_defined": true
    },
    "subscription_ids": [
      {}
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
hcloud RDS BatchModifySubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subscriptions": [
    {
      "id": "a59096a6-143c-4478-bec6-92b6b516d138",
      "result": "success"
    }
  ]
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
