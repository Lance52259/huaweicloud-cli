# ShowAlarmConfig

This API is used to obtain alarm configurations.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/alarm/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ShowAlarmConfig --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    object    -
  alarm_configs.[N].account_name
    string    -
  alarm_configs.[N].alarm_id
    string    -
  alarm_configs.[N].alarm_time_period
    integer    Alarm period: **0** (all day), **1** (8:00 to 22:00).
  alarm_configs.[N].alarm_type
    integer    Alarm type: **0** (attack), **1** (traffic threshold crossing), **2** (EIP unprotected), **3** (threat intelligence)
  alarm_configs.[N].enable_status
    integer    Alarm status: **0** (invalid), **1** (valid).
  alarm_configs.[N].frequency_count
    integer    Alarm triggering frequency.
  alarm_configs.[N].frequency_time
    integer    Alarm frequency time range, in minutes.
  alarm_configs.[N].language
    string    Alarm language: **zh-cn** (Chinese), **en-us** (English).
  alarm_configs.[N].name
    string    Notification group name.
  alarm_configs.[N].severity
    string    Alarm severity. If the value of **type** is **0** or **4**, the value of **severity** can be one or more values of **CRITICAL**, **HIGH**, **MEDIUM**, and **LOW** combined. If the value of **type** is **2**, **severity** can only be **3**.
  alarm_configs.[N].topic_urn
    string    URN of an alarm topic.
  alarm_configs.[N].username
    string    Username. Its value is **cfw**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_configs": [
    {
      "alarm_time_period": 0,
      "alarm_type": 1,
      "enable_status": 0,
      "severity": "1"
    },
    {
      "alarm_time_period": 0,
      "alarm_type": 2,
      "enable_status": 0,
      "severity": "3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
