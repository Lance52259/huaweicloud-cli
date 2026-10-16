# ShowAlarmStatistics

This API is used to collect statistics on instance alarms.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/alarm-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --start_time
    required    string    query    **Definition**:
    Query start time.
    **Constraints**:
    Up to seven days of data can be collected.
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Default Value**:
    N/A
  --top_num
    required    integer    query    **Definition**:
    Number of instances with the most alarms.
    **Constraints**:
    N/A
    **Range**:
    The value must be greater than 0.
    **Default Value**:
    5
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowAlarmStatistics --cli-profile=profileName --project_id=value --start_time=value --top_num=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_alarm_count
    integer    **Definition**:
    Total alarms.
    **Range**:
    N/A
  ring_percentage
    number    **Definition**:
    Period-over-period ratio.
    **Range**:
    A value of 0 indicates no change compared to the previous period. A null value indicates that no alarm was triggered in the previous period.
  instance_alarm_level_statistics.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
  instance_alarm_level_statistics.[N].instance_name
    string    **Definition**:
    Instance name.
    **Range**:
    N/A
  instance_alarm_level_statistics.[N].total_count
    integer    **Definition**:
    Total alarms.
    **Range**:
    N/A
  instance_alarm_level_statistics.[N].alarm_level_statistics.[N].count
    integer    **Definition**:
    Number of alarms.
    **Range**:
    N/A
  instance_alarm_level_statistics.[N].alarm_level_statistics.[N].level_name
    string    **Definition**:
    Alarm severity name.
    **Range**:
    - critical
    - major
    - minor
    - notice
  total_alarm_level_statistics.[N].count
    integer    **Definition**:
    Number of alarms.
    **Range**:
    N/A
  total_alarm_level_statistics.[N].level_name
    string    **Definition**:
    Alarm severity name.
    **Range**:
    - critical
    - major
    - minor
    - notice
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_alarm_level_statistics": [
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "565f961efa7c4a90bb1ac4585feaeae9in14",
      "instance_name": "gauss-chenxu210",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "466cc8ef46c24d6991d51227e07ebc92in14",
      "instance_name": "gauss-c537",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "51f3cd9335664a4aaf8b9bc7f445e18ein14",
      "instance_name": "gauss-3621",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "ea7e9403e49d40a6b5575de9fcc46583in14",
      "instance_name": "gauss-ha-iec",
      "total_count": 96
    },
    {
      "alarm_level_statistics": [
        {
          "count": 48,
          "level_name": "critical"
        },
        {
          "count": 48,
          "level_name": "major"
        },
        {
          "count": 0,
          "level_name": "minor"
        },
        {
          "count": 0,
          "level_name": "notice"
        }
      ],
      "instance_id": "e538d7fde3c8472b805e26248635b434in14",
      "instance_name": "gauss-iec-logger",
      "total_count": 96
    }
  ],
  "ring_percentage": -0.85,
  "total_alarm_count": 671,
  "total_alarm_level_statistics": [
    {
      "count": 336,
      "level_name": "critical"
    },
    {
      "count": 335,
      "level_name": "major"
    },
    {
      "count": 0,
      "level_name": "minor"
    },
    {
      "count": 0,
      "level_name": "notice"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
