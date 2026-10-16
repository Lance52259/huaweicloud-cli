# UpdateAlarm

This API is used to modify an alarm rule.
You can call the API V1 to configure only one alarm rule with one policy per resource. You are advised to use the console functions and APIs for [Batch Adding Resources to an Alarm Rule](AddAlarmRuleResources.xml), [Batch Deleting Resources from an Alarm Rule](DeleteAlarmRuleResources.xml), and [Modifying Policies in an Alarm Rule](UpdateAlarmRulePolicies.xml).

- Service: CES (CES)
- API Version: v1
- Request: `PUT /V1.0/{{project_id}}/alarms/{{alarm_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    **Definition**:
    Alarm rule ID.
    **Constraints**:
    N/A
    **Range**:
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. It contains 24 characters.
    **Default Value**:
    N/A
  --alarm_action_enabled
    optional    boolean    body    **Definition**
    Whether to enable alarm notifications.
    **Constraints**
    If **alarm_action_enabled** is set to **true**, **alarm_actions**, **ok_actions**, or both of them must be specified. If **alarm_actions** and **ok_actions** coexist, their **notificationList** values must be the same.
    **Range**
    The value can be:
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    false
  --alarm_actions.[N].[N].notificationList.[N]
    optional    array<string>    body    **Definition**
    Recipient ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --alarm_actions.[N].[N].type
    optional    string    body    **Definition**
    Alarm notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
    **Default Value**
    N/A
  --alarm_description
    optional    string    body    **Definition**
    Alarm description.
    **Constraints**
    N/A
    **Range**
    [0,256]
    **Default Value**
    N/A
  --alarm_level
    optional    integer    body    **Definition**
    Alarm severity.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **1**: critical.
    - **2**: major.
    - **3**: minor.
    - **4**: warning.
    **Default Value**
    2
  --alarm_name
    optional    string    body    **Definition**
    Alert rule name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --alarm_type
    optional    string    body    **Definition**
    Alarm type.
    **Constraints**
    N/A
    **Range**
    - **EVENT.SYS**: The alarm rule is created for system events.
    - **EVENT.CUSTOM**: The alarm rule is created for custom events.
    - **RESOURCE_GROUP**: The alarm rule is created for resource groups.
    - **MULTI_INSTANCE**: The alarm rule is created for specific resources.
    **Default Value**
    N/A
  --condition.comparison_operator
    optional    string    body    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
  --condition.count
    optional    integer    body    **Definition**
    Number of consecutive times that an alarm is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 5.
    **Default Value**
    N/A
  --condition.filter
    optional    string    body    **Definition**
    Data aggregation method.
    **Constraints**
    When **period** is set to **1** (original value), the **filter** field does not take effect. The default value of **filter** is **average**. The **filter** parameter takes effect only when **period** is greater than **1**.
    **Range**
    The value can be:
    - **average**
    - **variance**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
    **Default Value**
    N/A
  --condition.period
    optional    integer    body    **Definition**
    Metric period, in seconds. For details about the original metric period for each cloud service, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    
    **Constraints**
    N/A
    **Range**
    
    The value can be:
    - **0**: The alarm is triggered immediately. This value applies only to event scenarios.
    - **1**: original metric period. For example, if the original period of an RDS metric is 60s, the metric data is collected and calculated every 60s.
    - **300**: The metric data is collected and calculated every 5 minutes.
    - **1200**: The metric data is collected and calculated every 20 minutes.
    - **3600**: The metric data is collected and calculated every hour.
    - **14400**: The metric data is collected and calculated every 4 hours.
    - **86400**: The metric data is collected and calculated every day.
    
    **Default Value**
    N/A
  --condition.suppress_duration
    optional    integer    body    **Definition**
    Alarm suppression duration, in seconds. This parameter corresponds to the last field in the alarm policy when you create an alarm rule. This field is used to mitigate frequent alarm occurrences.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: A metric alarm is generated only once. An event alarm is not suppressed in the immediate triggering scenario, and is generated only once in the accumulated triggering scenario.
    - **300**: An alarm is generated every 5 minutes once the alarm triggering condition is met.
    - **600**: An alarm is generated every 10 minutes once the alarm triggering condition is met.
    - **900**: An alarm is generated every 15 minutes once the alarm triggering condition is met.
    - **1800**: An alarm is generated every 30 minutes once the alarm triggering condition is met.
    - **3600**: An alarm is generated every 60 minutes once the alarm triggering condition is met.
    - **10800**: An alarm is generated every 3 hours once the alarm triggering condition is met.
    - **21600**: An alarm is generated every 6 hours once the alarm triggering condition is met.
    - **43200**: An alarm is generated every 12 hours once the alarm triggering condition is met.
    - **86400**: An alarm is generated once every day once the alarm triggering condition is met.
    **Default Value**
    N/A
  --condition.unit
    optional    string    body    **Definition**
    Data unit.
    **Constraints**
    N/A
    **Range**
    0 to 32 characters
    **Default Value**
    N/A
  --condition.value
    optional    number    body    **Definition**
    Alarm threshold. For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**.
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
  --insufficientdata_actions.[N].[N].notificationList.[N]
    optional    array<string>    body    **Definition**
    Recipient ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --insufficientdata_actions.[N].[N].type
    optional    string    body    **Definition**
    Alarm notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
    **Default Value**
    N/A
  --ok_actions.[N].[N].notificationList.[N]
    optional    array<string>    body    **Definition**
    Recipient ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --ok_actions.[N].[N].type
    optional    string    body    **Definition**
    Alarm notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CES UpdateAlarm/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES UpdateAlarm/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
    "alarm_level": 1,
    "alarm_name": "value",
    "alarm_type": "value",
    "condition": {
      "comparison_operator": "value",
      "count": 1,
      "filter": "value",
      "period": 1,
      "suppress_duration": 1,
      "unit": "value",
      "value": 1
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
    ]
  },
  "path": {
    "alarm_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES UpdateAlarm/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
