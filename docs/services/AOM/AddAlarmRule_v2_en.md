# AddAlarmRule

This API is used to add a threshold rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/alarm-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_level
    required    integer    body    Alarm severity.
    Values: 1 (critical), 2 (major), 3 (minor), and 4 (warning).
  --alarm_rule_name
    required    string    body    Threshold rule name. 
    Enter a maximum of 100 characters and do not start or end with a special character. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --comparison_operator
    required    string    body    Comparison operator. Options: <: less than the threshold; >: greater than the threshold; <=: less than or equal to the threshold; >=: greater than or equal to the threshold.
  --dimensions.[N].name
    required    string    body    Dimension name.
  --dimensions.[N].value
    required    string    body    Dimension value.
  --evaluation_periods
    required    integer    body    Interval.
  --metric_name
    required    string    body    Time series name. Length: 1 to 255 characters.
  --namespace
    required    string    body    Time series objects' namespace.
  --period
    required    integer    body    Statistical period. Options: 60000: one minute; 300000: five minutes; 900000: 15 minutes; 3600000: one hour.
  --statistic
    required    string    body    Statistic.
  --threshold
    required    string    body    Threshold value.
  --unit
    required    string    body    Time series unit.
  --action_enabled
    optional    boolean    body    Whether to enable notification.
  --alarm_actions.[N]
    optional    array<string>    body    List of alarm notifications.
  --alarm_advice
    optional    string    body    Alarm clearance suggestion.
  --alarm_description
    optional    string    body    Threshold rule description.
  --insufficient_data_actions.[N]
    optional    array<string>    body    List of insufficient data notifications.
  --is_turn_on
    optional    boolean    body    Whether to enable the threshold rule.
  --ok_actions.[N]
    optional    array<string>    body    List of normal status notifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM AddAlarmRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM AddAlarmRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_enabled": true,
    "alarm_actions": [
      {}
    ],
    "alarm_advice": "string",
    "alarm_description": "string",
    "alarm_level": 1,
    "alarm_rule_name": "string",
    "comparison_operator": "\u003c",
    "dimensions": [
      {
        "name": "string",
        "value": "string"
      }
    ],
    "evaluation_periods": 0,
    "insufficient_data_actions": [
      {}
    ],
    "is_turn_on": true,
    "metric_name": "string",
    "namespace": "string",
    "ok_actions": [
      {}
    ],
    "period": 60000,
    "statistic": "maximum",
    "threshold": "string",
    "unit": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM AddAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_rule_id
    integer    Threshold rule ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_rule_id": 1134050083814244400
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02001102",
  "error_msg": "this Threshold rule name has been existed",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AOM.02001500",
  "error_msg": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
