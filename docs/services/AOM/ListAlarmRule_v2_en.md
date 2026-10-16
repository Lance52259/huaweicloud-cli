# ListAlarmRule

This API is used to query the threshold rule list.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarm-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum number of returned records. Value range: 1–1000. Default value: 1000.
  --offset
    optional    string    query    Pagination information.
```

## Examples

```bash
hcloud AOM ListAlarmRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  meta_data.count
    integer    Number of returned records.
  meta_data.start
    string    Start of the next page, which is used for pagination. null: No more data.
  meta_data.total
    integer    Total number of records.
  thresholds.[N].action_enabled
    boolean    Whether to enable notification.
  thresholds.[N].alarm_actions.[N]
    array<string>    List of alarm notifications.
  thresholds.[N].alarm_advice
    string    Alarm clearance suggestion.
  thresholds.[N].alarm_description
    string    Threshold rule description.
  thresholds.[N].alarm_level
    string    Alarm severity.
  thresholds.[N].alarm_rule_id
    string    Threshold rule ID.
  thresholds.[N].alarm_rule_name
    string    Threshold rule name.
  thresholds.[N].comparison_operator
    string    Comparison operator.
  thresholds.[N].dimensions.[N].name
    string    Dimension name.
  thresholds.[N].dimensions.[N].value
    string    Dimension value.
  thresholds.[N].evaluation_periods
    integer    Interval.
  thresholds.[N].id_turn_on
    boolean    Whether to enable the threshold rule.
  thresholds.[N].insufficient_data_actions.[N]
    array<string>    List of insufficient data notifications.
  thresholds.[N].metric_name
    string    Time series name.
  thresholds.[N].namespace
    string    Time series objects' namespace.
  thresholds.[N].ok_actions.[N]
    array<string>    List of normal status notifications.
  thresholds.[N].period
    integer    Statistical period.
  thresholds.[N].policy_name
    string    Threshold rule name.
  thresholds.[N].resources.[N]
    array<string>    Resource information (discarded).
  thresholds.[N].state_reason
    string    Cause description.
  thresholds.[N].state_updated_timestamp
    string    Time when the status was updated.
  thresholds.[N].state_value
    string    Service status.
  thresholds.[N].statistic
    string    Statistic.
  thresholds.[N].threshold
    string    Threshold value.
  thresholds.[N].type
    string    Threshold rule type.
  thresholds.[N].unit
    string    Threshold unit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_data": [
    {
      "count": 10,
      "total": 100
    }
  ],
  "thresholds": [
    {
      "action_enable": false,
      "alarm_actions": null,
      "alarm_advice": null,
      "alarm_description": null,
      "alarm_level": 3,
      "alarm_rule_id": 2137,
      "alarm_rule_name": "aom_rule",
      "comparison_operator": "\u003e=",
      "dimensions": [
        {
          "name": "appName"
        },
        {
          "value": "rhm-broker"
        }
      ],
      "evaluation_periods": 1,
      "id_turn_on": true,
      "insufficient_data_actions": null,
      "metric_name": "cpuCoreLimit",
      "namespace": "PAAS.CONTAINER",
      "ok_actions": null,
      "period": 60000,
      "policy_name": "23,",
      "resources": [],
      "state_reason": null,
      "state_updated_timestamp": null,
      "state_value": "alarm",
      "statistic": "average",
      "threshold": 0,
      "type": "single,",
      "unit": "Core"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02003SVCSTG_AMS_4000123",
  "error_msg": "The rule does not exist",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
