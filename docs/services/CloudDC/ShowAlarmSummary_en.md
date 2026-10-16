# ShowAlarmSummary

This API is used to query the server alarm overview.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/alarms/summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CloudDC ShowAlarmSummary --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarm_levels.[N].alarm_level
    integer    Alarm severity.
  alarm_levels.[N].alarm_number
    integer    The number of alarms.
  alarm_devices.[N].alarm_device
    string    Alarm hardware.
  alarm_devices.[N].alarm_number
    integer    The number of alarms.
  alarm_hosts.[N].resource_name
    string    Resource name.
  alarm_hosts.[N].resource_id
    string    Resource ID.
  alarm_hosts.[N].alarm_infos.[N].alarm_device
    string    Alarm device.
  alarm_hosts.[N].alarm_infos.[N].alarm_number
    integer    The number of alarms.
  alarm_hosts.[N].alarm_infos.[N].alarm_duration
    integer    Alarm generation time.
  alarm_groups.[N].label
    string    A label.
  alarm_groups.[N].alarm_devices.[N].alarm_device
    string    Alarm hardware.
  alarm_groups.[N].alarm_devices.[N].alarm_number
    integer    The number of alarms.
  alarm_groups.[N].sns.[N]
    array<string>    sn
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_devices": [
    {
      "alarm_device": "string",
      "alarm_number": 0
    }
  ],
  "alarm_groups": [
    {
      "alarm_devices": [
        {
          "alarm_device": "string",
          "alarm_number": 0
        }
      ],
      "label": "string",
      "sns": [
        "string"
      ]
    }
  ],
  "alarm_hosts": [
    {
      "alarm_infos": [
        {
          "alarm_device": "string",
          "alarm_duration": 0,
          "alarm_number": 0
        }
      ],
      "resource_id": "string",
      "resource_name": "string"
    }
  ],
  "alarm_levels": [
    {
      "alarm_level": 0,
      "alarm_number": 0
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
