# ModifyAlarmRule

Modify an alarm rule.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://ip:port/v1.0/{projectId}/alarms/{alarm_id}"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /V1.0/{{project_id}}/alarms/{{alarm_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    Indicates the alarm rule ID.
  --alarm_action_enabled
    optional    boolean    body    Indicates whether to enable the trigger action of this alarm. The default value is true. If alarm_action_enabled is set to true, at least one of the alarm_actions, insufficientdata_actions, and ok_actions parameters must be set.
  --alarm_actions.[N].notificationList.[N]
    optional    array<string>    body    Indicates the topic URN list of recipients. The list can contain a maximum of 5 data records. Topic URNs can be obtained from SMN. Currently, this parameter is not supported.
  --alarm_actions.[N].type
    optional    string    body    Indicates the alarm action type. The value can be notification (email notification, not supported currently), autoscaling (for AS), or groupwatch (for RTS).
  --alarm_description
    optional    string    body    Indicates the alarm description. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --alarm_name
    optional    string    body    Indicates the alarm name. The value can contain 1 to 128 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed. This field cannot be modified.
  --condition.comparison_operator
    optional    string    body    Indicates the comparative condition of the alarm threshold. The value can be >, =, <, >=, or <=.
  --condition.count
    optional    integer    body    Indicates the times of consecutive occurrences. The value ranges from 1 to 5.
  --condition.filter
    optional    string    body    Indicates the data aggregation manner. The value can be max (maximum value), min (minimum value), average (average value), sum, or variance.
  --condition.period
    optional    integer    body    Indicates the alarm checking period, in seconds. The value can be 1 (real time), 300, 1200, 3600, 14400, or 86400.
  --condition.unit
    optional    string    body    Indicates the data unit. The value can contain 1 to 10 characters.
  --condition.value
    optional    string    body    Indicates the alarm threshold. The value ranges from 0 to Number.MAX_VALUE (for example, 1.7976931348623157e+308).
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

Run `hcloud ManageOneOCHCS ModifyAlarmRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ModifyAlarmRule --skeleton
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
    "alarm_name": "value",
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
    "alarm_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ModifyAlarmRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
