# ShowAlarmTrend

This API is used to query the server overview, server startup status, and server operating status.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/alarms/trend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --from
    required    string    query    Query start timestamp, in seconds. The value of **from** must be less than that of **to**.
  --to
    required    string    query    Query end timestamp, in seconds. The value of **from** must be less than that of **to**.
```

## Examples

```bash
hcloud CloudDC ShowAlarmTrend --cli-profile=profileName --project_id=value --from=value --to=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  fault_hosts.[N].fault_date
    string    Alarm generation time.
  fault_hosts.[N].new_fault_host
    integer    The number of new faulty servers.
  fault_hosts.[N].fault_host.[N]
    array<string>    SN of a faulty server.
  alarm_daily_new_trends.[N].alarm_date
    string    Alarm generation time.
  alarm_daily_new_trends.[N].alarm_devices.[N].alarm_device
    string    Alarm hardware.
  alarm_daily_new_trends.[N].alarm_devices.[N].alarm_number
    integer    The number of alarms.
  alarm_daily_new_trends.[N].alarm_levels.[N].alarm_level
    integer    Alarm severity.
  alarm_daily_new_trends.[N].alarm_levels.[N].alarm_number
    integer    The number of alarms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_daily_new_trends": [
    {
      "alarm_date": "string",
      "alarm_devices": [
        {
          "alarm_device": "string",
          "alarm_number": 0
        }
      ],
      "alarm_levels": [
        {
          "alarm_level": 0,
          "alarm_number": 0
        }
      ]
    }
  ],
  "fault_hosts": [
    {
      "fault_date": "string",
      "fault_host": [
        "string"
      ],
      "new_fault_host": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
