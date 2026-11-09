# CreateSubscription

This API is used to create subscriptions for a specified instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions`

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
  --subscriptions.[N].initialize_at
    required    string    body    Initialization type.
  --subscriptions.[N].subscription_database
    required    string    body    Subscription database name.
  --subscriptions.[N].subscription_type
    required    string    body    Subscription type.
  --current_publication_id
    optional    string    body    ID of the publication that subscriptions are created for.
  --subscriptions.[N].bak_bucket_name
    optional    string    body    Name of the OBS bucket where the backup file is stored.
    If bak_file_name is left empty, bak_bucket_name is invalid.
    If bak_bucket_name is left empty, the backup file is from RDS.
    If bak_bucket_name is not left empty, the backup file is from your OBS bucket.
  --subscriptions.[N].bak_file_name
    optional    string    body    Backup file name. If the value is not empty, the initialization uses the backup file.
  --subscriptions.[N].independent_agent
    optional    boolean    body    Whether an independent distribution agent is used.
    
    true：An agent is used.
    false：No agent is used.
  --subscriptions.[N].initialize_info.backup_id
    optional    string    body    ID of the backup file used for initialization.
  --subscriptions.[N].initialize_info.bucket_name
    optional    string    body    Name of the OBS bucket where the backup file is stored.
  --subscriptions.[N].initialize_info.file_name
    optional    string    body    Name of the backup file in the OBS bucket.
  --subscriptions.[N].initialize_info.file_path
    optional    string    body    Path of the backup file in the OBS bucket.
  --subscriptions.[N].initialize_info.file_source
    optional    string    body    File source used for initialization.
  --subscriptions.[N].initialize_info.overwrite_restore
    optional    boolean    body    Whether to use the backup file to overwrite the subscription database.
  --subscriptions.[N].job_schedule.daily_frequency.active_end_time
    optional    string    body    Last execution time, in the format of HH:mm:ss. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --subscriptions.[N].job_schedule.daily_frequency.active_start_time
    optional    string    body    Time of the first execution on each day. If freq_subday_type is set to once, the task is executed only once a day. The value is in HH:mm:ss format.
  --subscriptions.[N].job_schedule.daily_frequency.freq_interval_unit
    optional    string    body    Execution interval unit. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --subscriptions.[N].job_schedule.daily_frequency.freq_subday_interval
    optional    integer    body    Execution interval. This parameter is mandatory when the task is executed multiple times a day. It does not take effect when the task is executed only once a day.
  --subscriptions.[N].job_schedule.daily_frequency.freq_subday_type
    optional    string    body    Daily frequency type.
  --subscriptions.[N].job_schedule.duration.active_end_date
    optional    string    body    Last execution date, in the format of yyyy-MM-dd. By default, the execution does not end.
  --subscriptions.[N].job_schedule.duration.active_start_date
    optional    string    body    First execution date, in the format of yyyy-MM-dd.
  --subscriptions.[N].job_schedule.frequency.freq_interval
    optional    integer    body    Execution interval.
  --subscriptions.[N].job_schedule.frequency.freq_interval_day_monthly
    optional    integer    body    Monthly execution dates. This parameter is mandatory when freq_type is set to monthly_day.
    If freq_type is not set to monthly_day, this parameter does not take effect.
  --subscriptions.[N].job_schedule.frequency.freq_interval_monthly
    optional    string    body    Days in a week when the task is executed in the current month. This parameter is mandatory when freq_type is set to monthly_week.
    If freq_type is not set to monthly_week, this parameter does not take effect.
  --subscriptions.[N].job_schedule.frequency.freq_interval_weekly.[N]
    optional    array<string>    body    Days in a week when the task is executed. This parameter is mandatory when freq_type is set to weekly.
    If freq_type is not set to weekly, this parameter does not take effect.
  --subscriptions.[N].job_schedule.frequency.freq_relative_interval_monthly
    optional    string    body    Week in a month when the task is executed. This parameter is mandatory when freq_type is set to monthly_week.
    If freq_type is not set to monthly_week, this parameter does not take effect.
  --subscriptions.[N].job_schedule.frequency.freq_type
    optional    string    body    Frequency type of the schedule.
  --subscriptions.[N].job_schedule.id
    optional    string    body    Schedule ID.
  --subscriptions.[N].job_schedule.job_schedule_type
    optional    string    body    Schedule type.
    
    automatically：The task starts when the SQL Server Agent is started.
    cpu_idle：The task starts when the CPU is idle.
    recurring：The task is executed repeatedly.
    one_time：The task is executed only once.
  --subscriptions.[N].job_schedule.one_time_occurrence.active_start_date
    optional    string    body    Execution date, in the format of yyyy-MM-dd.
  --subscriptions.[N].job_schedule.one_time_occurrence.active_start_time
    optional    string    body    Execution time, in the format of HH:mm:ss.
  --subscriptions.[N].local_subscription.publication_id
    optional    string    body    Publication ID of the cloud instance when local subscriptions are created.
  --subscriptions.[N].local_subscription.publication_name
    optional    string    body    Publication name of the cloud instance when local subscriptions are created.
  --subscriptions.[N].publication_subscription.subscription_instance_id
    optional    string    body    Subscriber instance ID when the subscriber is a cloud instance.
  --subscriptions.[N].publication_subscription.user_info.login_user_name
    optional    string    body    Login name.
  --subscriptions.[N].publication_subscription.user_info.login_user_password
    optional    string    body    Login password.
  --subscriptions.[N].publication_subscription.user_info.server_ip
    optional    string    body    Server IP address.
  --subscriptions.[N].publication_subscription.user_info.server_name
    optional    string    body    Server name.
  --subscriptions.[N].publication_subscription.user_info.server_port
    optional    integer    body    Port number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateSubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "current_publication_id": "value",
    "subscriptions": [
      {
        "bak_bucket_name": "value",
        "bak_file_name": "value",
        "independent_agent": true,
        "initialize_at": "value",
        "initialize_info": {
          "backup_id": "value",
          "bucket_name": "value",
          "file_name": "value",
          "file_path": "value",
          "file_source": "value",
          "overwrite_restore": true
        },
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
        "local_subscription": {
          "publication_id": "value",
          "publication_name": "value"
        },
        "publication_subscription": {
          "subscription_instance_id": "value",
          "user_info": {
            "login_user_name": "rdsuser",
            "login_user_password": "password",
            "server_ip": "192.168.0.1",
            "server_name": "MSSQL-DAF72D40\\MSSQL2017STD",
            "server_port": "1433"
          }
        },
        "subscription_database": "value",
        "subscription_type": "value"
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
hcloud RDS CreateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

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
