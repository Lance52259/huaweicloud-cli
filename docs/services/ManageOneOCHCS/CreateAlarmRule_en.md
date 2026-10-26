# CreateAlarmRule

Create an alarm rule.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://ip:port/v1.0/{projectId}/alarms"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/alarms`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_name
    required    string    body    Indicates the alarm name. The value can contain 1 to 128 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --condition.comparison_operator
    required    string    body    Indicates the comparative condition of the alarm threshold. The value can be >, =, <, >=, or <=.
  --condition.count
    required    integer    body    Indicates the times of consecutive occurrences. The value ranges from 1 to 5.
  --condition.filter
    required    string    body    Indicates the data aggregation manner. The value can be max (maximum value), min (minimum value), average (average value), sum, or variance.
  --condition.period
    required    integer    body    Indicates the alarm checking period, in seconds. The value can be 1 (real time), 300, 1200, 3600, 14400, or 86400.
  --condition.value
    required    string    body    Indicates the alarm threshold. The value ranges from 0 to Number.MAX_VALUE (for example, 1.7976931348623157e+308).
  --metric.dimensions.[N].name
    required    string    body    Indicates the alarm dimension name. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --metric.dimensions.[N].value
    required    string    body    Indicates the alarm dimension description. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --metric.metric_name
    required    string    body    Indicates the indicator name. The value must start with a letter, and can contain 1 to 64 characters. Only digits, uppercase letters, lowercase letters, and underscores (_) are allowed.
  --metric.namespace
    required    string    body    Indicates the indicator namespace. The value must start with a letter, and can contain 3 to 32 characters. Only digits, uppercase letters, lowercase letters, and underscores (_) are allowed.
  --alarm_action_enabled
    optional    boolean    body    Indicates whether to enable the trigger action of this alarm. The default value is true. If alarm_action_enabled is set to true, at least one of the alarm_actions, insufficientdata_actions, and ok_actions parameters must be set.
  --alarm_actions.[N].notificationList.[N]
    optional    array<string>    body    Indicates the topic URN list of recipients. The list can contain a maximum of 5 data records. Topic URNs can be obtained from SMN. Currently, this parameter is not supported.
  --alarm_actions.[N].type
    optional    string    body    Indicates the alarm action type. The value can be notification (email notification, not supported currently), autoscaling (for AS), or groupwatch (for RTS).
  --alarm_description
    optional    string    body    Indicates the alarm description. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --alarm_enabled
    optional    boolean    body    Indicates whether to enable this alarm. The default value is true.
  --alarm_level
    optional    string    body    Indicates the alarm level. The default value is two.
  --alarm_type
    optional    string    body    Indicates the alarm type.
  --condition.unit
    optional    string    body    Indicates the data unit. The value can contain 1 to 10 characters.
  --insufficientdata_actions.[N].notificationList.[N]
    optional    array<string>    body    Indicates the topic URN list of recipients. The list can contain a maximum of 5 data records. Topic URNs can be obtained from SMN. Currently, this parameter is not supported.
  --insufficientdata_actions.[N].type
    optional    string    body    Indicates the alarm action type. The value can be notification (email notification, not supported currently), autoscaling (for AS), or groupwatch (for RTS).
  --ok_actions.[N].notificationList.[N]
    optional    array<string>    body    Indicates the topic URN list of recipients. The list can contain a maximum of 5 data records. Topic URNs can be obtained from SMN. Currently, this parameter is not supported.
  --ok_actions.[N].type
    optional    string    body    Indicates the alarm action type. The value can be notification (email notification, not supported currently), autoscaling (for AS), or groupwatch (for RTS).
  --regionId
    optional    string    body    Region ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateAlarmRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateAlarmRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_action_enabled": true,
    "alarm_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "alarm_description": "value",
    "alarm_enabled": true,
    "alarm_level": "value",
    "alarm_name": "value",
    "alarm_type": "value",
    "condition": {
      "comparison_operator": "value",
      "count": 1,
      "filter": "value",
      "period": 1,
      "unit": "value",
      "value": "value"
    },
    "insufficientdata_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "metric_name": "value",
      "namespace": "value"
    },
    "ok_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "regionId": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "alarm_id": "al1450321795427dR8p5mQBo"
}
```

## Common Error Codes

No built-in error code data for this service.
