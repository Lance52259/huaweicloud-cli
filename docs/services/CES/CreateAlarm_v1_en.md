# CreateAlarm

This API is used to create an alarm rule. For API V1, only an alarm rule can be configured for a single resource. You are advised to use [Creating Alarm Rules (Recommended)](CreateAlarmRules.xml) to work with the console.

- Service: CES (CES)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/alarms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_name
    required    string    body    **Definition**
    Alarm name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain digits, letters, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --condition.comparison_operator
    required    string    body    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
  --condition.count
    required    integer    body    **Definition**
    Number of consecutive times that an alarm is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 5.
    **Default Value**
    N/A
  --condition.filter
    required    string    body    **Definition**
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
    required    integer    body    **Definition**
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
  --condition.value
    required    number    body    **Definition**
    Alarm threshold. For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**.
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
  --metric.metric_name
    required    string    body    **Definition**
    Metric name of the resource. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency. For details about the metric names of each service, see their documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and allow 1 to 96 characters. It can only contain letters, digits, and underscores (_).
    **Default Value**
    N/A
  --metric.namespace
    required    string    body    **Definition**
    Metric namespace. For example, the ECS namespace is **SYS.ECS**, and the DDS namespace is **SYS.DDS**. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us.api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    When **alarm_type**is set to **EVENT.SYS** or **EVENT.CUSTOM**, you can leave this parameter empty.
    **Range**
    The value is in the service.item format and allows 3 to 32 characters. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_).
    **Default Value**
    N/A
  --alarm_action_begin_time
    optional    string    body    **Definition**
    Time when alarm notifications were enabled.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --alarm_action_enabled
    optional    boolean    body    **Definition**
    Whether to enable alarm notifications when the alarm is triggered.
    **Constraints**
    If this parameter is left blank, the default value **true** is used. In this case, **alarm_actions**, **ok_actions**, or both of them must be specified. If both **alarm_actions** and **ok_actions** are specified, their **notification_list** values must be the same.
    **Range**
    A boolean value.
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  --alarm_action_end_time
    optional    string    body    **Definition**
    Time when alarm notifications were disabled.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --alarm_actions.[N].notificationList.[N]
    optional    array<string>    body    **Definition**
    Recipient ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --alarm_actions.[N].type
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
  --alarm_enabled
    optional    boolean    body    **Definition**
    Whether to enable the alarm rule.
    **Constraints**
    N/A
    **Range**
    A boolean value, which can be:
    - **true**: enable
    - **false**: disable
    **Default Value**
    true
  --alarm_level
    optional    integer    body    **Definition**
    Alarm severity.
    **Constraints**
    N/A
    **Range**
    The value can only be **1** (critical), **2** (major), **3** (minor), or **4** (warning).
    **Default Value**
    2
  --alarm_type
    optional    string    body    **Definition**
    Alarm type.
    **Constraints**
    For event alarms, the alarm type is **EVENT.SYS** (system events) or **EVENT.CUSTOM** (custom events).
    For alarms generated for resource groups, the alarm type is **RESOURCE_GROUP**.
    For alarms generated for specific resources, the alarm type is **MULTI_INSTANCE**.
    **Range**
    - **EVENT.SYS**: The alarm rule is created for system events.
    - **EVENT.CUSTOM**: The alarm rule is created for custom events.
    - **RESOURCE_GROUP**: The alarm rule is created for resource groups.
    - **MULTI_INSTANCE**: The alarm rule is created for specific resources.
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
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID. For details about how to query the enterprise project ID, see [[Obtaining a Project ID](https://support.huaweicloud.com/en-us/api-ces/ces_03_0057.html)](tag:hc)[[Obtaining a Project ID](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0057.html)](tag:hk)[[Obtaining a Project ID](https://support.huaweicloud.com/eu/api-ces/ces_03_0057.html)](tag:hws_eu)[[Obtaining a Project ID](ces_03_0057.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    0 or 32 characters.
    **Default Value**
    **0** (default enterprise project)
  --insufficientdata_actions.[N].notificationList.[N]
    optional    array<string>    body    **Definition**
    Recipient ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --insufficientdata_actions.[N].type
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
  --metric.dimensions.[N].name
    optional    string    body    **Definition**
    Monitoring dimension name. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). 1 to 32 characters.
    **Default Value**
    N/A
  --metric.dimensions.[N].value
    optional    string    body    **Definition**
    Mandatory. Monitoring dimension value, for example, the ECS ID.
    **Constraints**
    N/A
    **Range**
    0 to 256 characters.
    **Default Value**
    N/A
  --metric.resource_group_id
    optional    string    body    **Definition**
    ID of the resource group selected during the alarm rule creation.
    **Constraints**
    If you create alarm rules for resource groups, you must specify **resource_group_id** and **name**, enter at least one dimension for **dimensions**, and set **alarm_type** to **RESOURCE_GROUP**, for example, **rg1603786526428bWbVmk4rP**.
    **Range**
    The value allows 0 to 64 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --ok_actions.[N].notificationList.[N]
    optional    array<string>    body    **Definition**
    Recipient ID.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --ok_actions.[N].type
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateAlarm/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateAlarm/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_action_begin_time": "string",
    "alarm_action_enabled": true,
    "alarm_action_end_time": "string",
    "alarm_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "notification"
      }
    ],
    "alarm_description": "string",
    "alarm_enabled": true,
    "alarm_level": 2,
    "alarm_name": "alarm-lxy-rg-RDS",
    "alarm_type": "MULTI_INSTANCE",
    "condition": {
      "comparison_operator": "\u003e=",
      "count": 1,
      "filter": "average",
      "period": 300,
      "suppress_duration": 86400,
      "unit": "%",
      "value": 0
    },
    "enterprise_project_id": 0,
    "insufficientdata_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "notification"
      }
    ],
    "metric": {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4052"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "SYS.RDS",
      "resource_group_id": "rg1689839544034Me5WJgXrv"
    },
    "ok_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "notification"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateAlarm/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  alarm_id
    string    Alarm rule ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "alarm_id": "al1604473956229Ym1m1Wx6e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
