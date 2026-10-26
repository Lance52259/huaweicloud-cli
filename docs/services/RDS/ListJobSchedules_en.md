# ListJobSchedules

Querying the Scheduled Task Policy of the Database

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/db-job/schedules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried. The default value is 10. The value cannot be a negative number. The minimum value is 1 and the maximum value is 200.
  --offset
    optional    integer    query    Index position, which indicates the offset. The query starts from the data record after the specified number of offset records. The default value is 0, indicating that the query starts from the first data record. The value must be a number and cannot be a negative number.
  --schedule_id
    optional    string    query    Policy ID
  --schedule_type
    optional    string    query    Policy type. The value can be snapshot (snapshot policy) or sync (synchronization policy). By default, all types are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListJobSchedules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListJobSchedules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "schedule_id": "value",
    "schedule_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListJobSchedules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "schedules": [
    {
      "daily_frequency": {
        "active_end_time": "23:59:59",
        "active_start_time": "00:00:00",
        "freq_interval_unit": "minute",
        "freq_subday_interval": 1,
        "freq_subday_type": "multiple"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_type": "daily"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01",
      "schedule_type": "snapshot",
      "user_defined": false
    },
    {
      "daily_frequency": {
        "active_start_time": "02:00:00",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_weekly": [
          "Sunday"
        ],
        "freq_type": "weekly"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa04",
      "schedule_type": "snapshot",
      "user_defined": false
    },
    {
      "daily_frequency": {
        "active_start_time": "02:00:00",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_day_monthly": 1,
        "freq_type": "monthly_day"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01",
      "schedule_type": "snapshot",
      "user_defined": false
    },
    {
      "daily_frequency": {
        "active_start_time": "02:00:00",
        "freq_subday_type": "once"
      },
      "duration": {
        "active_end_date": "2099-12-31",
        "active_start_date": "1990-01-01"
      },
      "frequency": {
        "freq_interval": 1,
        "freq_interval_monthly": "Sunday",
        "freq_relative_interval_monthly": "first",
        "freq_type": "monthly_week"
      },
      "id": "569d69c2-53e5-4bef-a356-d7ea2ff6fa01",
      "schedule_type": "snapshot",
      "user_defined": false
    }
  ],
  "total_count": 4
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
